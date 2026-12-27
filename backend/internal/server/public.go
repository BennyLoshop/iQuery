package server

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"iquery/internal/model"
)

type publicSurveyDTO struct {
	Code         string           `json:"code"`
	Title        string           `json:"title"`
	Description  string           `json:"description"`
	ThankYouText string           `json:"thankYouText"`
	Questions    []model.Question `json:"questions"`
}

type submitRequest struct {
	Answers    []model.AnswerInput `json:"answers"`
	DurationMs int64               `json:"durationMs"`
}

type submitResponse struct {
	SubmissionID string    `json:"submissionId"`
	SubmittedAt  time.Time `json:"submittedAt"`
	ThankYouText string    `json:"thankYouText"`
}

func (a *App) handlePublicSurvey(c *gin.Context) {
	survey, questions, err := a.loadSurveyByCode(c.Param("code"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		a.apiError(c, http.StatusNotFound, "SURVEY_NOT_FOUND", "问卷不存在或链接不正确")
		return
	}
	if err != nil {
		a.internalError(c, err)
		return
	}
	if status, code, message, ok := publicAvailability(survey, time.Now().UTC()); !ok {
		a.apiError(c, status, code, message)
		return
	}
	if questions == nil {
		questions = []model.Question{}
	}
	a.writeData(c, http.StatusOK, publicSurveyDTO{
		Code:         survey.Code,
		Title:        survey.Title,
		Description:  survey.Description,
		ThankYouText: survey.Settings.ThankYouText,
		Questions:    questions,
	})
}

func (a *App) handlePublicSubmit(c *gin.Context) {
	now := time.Now().UTC()
	if !a.limiter.Allow("submit-ip:"+c.ClientIP(), 60, time.Minute, now) ||
		!a.limiter.Allow("submit-survey:"+c.ClientIP()+":"+c.Param("code"), 30, time.Minute, now) {
		a.apiError(c, http.StatusTooManyRequests, "RATE_LIMITED", "提交过于频繁，请稍后再试")
		return
	}
	survey, questions, err := a.loadSurveyByCode(c.Param("code"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		a.apiError(c, http.StatusNotFound, "SURVEY_NOT_FOUND", "问卷不存在或链接不正确")
		return
	}
	if err != nil {
		a.internalError(c, err)
		return
	}
	if status, code, message, ok := publicAvailability(survey, now); !ok {
		a.apiError(c, status, code, message)
		return
	}

	var request submitRequest
	if !a.decodeBody(c, &request) {
		return
	}
	answers, verr := validateSubmission(questions, request.Answers)
	if verr != nil {
		a.apiError(c, http.StatusBadRequest, verr.Code, verr.Message)
		return
	}

	duration := request.DurationMs
	if duration < 0 {
		duration = 0
	}
	if duration > 24*60*60*1000 {
		duration = 24 * 60 * 60 * 1000
	}
	submission := model.Submission{
		ID:          model.NewID("sub", 10),
		SurveyID:    survey.ID,
		SubmittedAt: now,
		DurationMs:  duration,
		IPHash:      a.hashIP(c.ClientIP()),
		UserAgent:   truncateRunes(strings.TrimSpace(c.Request.UserAgent()), 500),
	}
	for i := range answers {
		answers[i].SubmissionID = submission.ID
	}
	err = a.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&submission).Error; err != nil {
			return err
		}
		if err := tx.Create(&answers).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		a.internalError(c, err)
		return
	}
	a.writeData(c, http.StatusCreated, submitResponse{
		SubmissionID: submission.ID,
		SubmittedAt:  submission.SubmittedAt,
		ThankYouText: survey.Settings.ThankYouText,
	})
}

func (a *App) loadSurveyByCode(code string) (*model.Survey, []model.Question, error) {
	var survey model.Survey
	if err := a.db.First(&survey, "code = ?", code).Error; err != nil {
		return nil, nil, err
	}
	questions := make([]model.Question, 0)
	if err := a.db.Where("survey_id = ?", survey.ID).Order("position ASC").Find(&questions).Error; err != nil {
		return nil, nil, err
	}
	return &survey, questions, nil
}

func publicAvailability(s *model.Survey, now time.Time) (int, string, string, bool) {
	switch s.Status {
	case model.SurveyStatusDraft:
		return http.StatusNotFound, "SURVEY_NOT_FOUND", "问卷不存在或链接不正确", false
	case model.SurveyStatusClosed:
		return http.StatusConflict, "SURVEY_CLOSED", "问卷已关闭，无法填写", false
	}
	if s.Settings.StartAt != nil && now.Before(*s.Settings.StartAt) {
		return http.StatusForbidden, "SURVEY_NOT_STARTED", "问卷尚未开始，暂时无法填写", false
	}
	if s.Settings.EndAt != nil && now.After(*s.Settings.EndAt) {
		return http.StatusConflict, "SURVEY_CLOSED", "问卷已截止，无法填写", false
	}
	return 0, "", "", true
}

func validateSubmission(questions []model.Question, inputs []model.AnswerInput) ([]model.Answer, *validationError) {
	inputByQuestion := make(map[string]model.AnswerInput, len(inputs))
	for _, input := range inputs {
		if _, exists := inputByQuestion[input.QuestionID]; exists {
			return nil, newValidationError("提交内容包含重复的题目")
		}
		inputByQuestion[input.QuestionID] = input
	}
	known := make(map[string]struct{}, len(questions))
	for _, question := range questions {
		known[question.ID] = struct{}{}
	}
	for questionID := range inputByQuestion {
		if _, ok := known[questionID]; !ok {
			return nil, newValidationError("提交内容包含未知题目")
		}
	}

	answers := make([]model.Answer, 0, len(questions))
	for index, question := range questions {
		input := inputByQuestion[question.ID]
		prefix := fmt.Sprintf("第 %d 题：", index+1)
		value, hasAnswer, verr := validateAnswer(question, input, prefix)
		if verr != nil {
			return nil, verr
		}
		if !hasAnswer {
			continue
		}
		answers = append(answers, model.Answer{QuestionID: question.ID, Value: value})
	}
	if len(answers) == 0 {
		return nil, newValidationError("请至少填写一道题目")
	}
	return answers, nil
}

func validateAnswer(question model.Question, input model.AnswerInput, prefix string) (model.AnswerValue, bool, *validationError) {
	switch question.Type {
	case model.QuestionSingle, model.QuestionSelect:
		if input.OtherSelected && !(question.Type == model.QuestionSingle && question.AllowOther) {
			return model.AnswerValue{}, false, newValidationError(prefix + "该题不支持“其它”选项")
		}
		if len(input.OptionIDs)+boolToInt(input.OtherSelected) > 1 {
			return model.AnswerValue{}, false, newValidationError(prefix + "只能选择一个选项")
		}
		if len(input.OptionIDs) == 0 && !input.OtherSelected {
			if question.Required {
				return model.AnswerValue{}, false, newValidationError(prefix + "此题为必答题")
			}
			return model.AnswerValue{}, false, nil
		}
		value := model.AnswerValue{}
		if input.OtherSelected {
			text := strings.TrimSpace(input.OtherText)
			if text == "" {
				return model.AnswerValue{}, false, newValidationError(prefix + "请填写“其它”内容")
			}
			if runeCount(text) > question.OtherMaxLength {
				return model.AnswerValue{}, false, newValidationError(fmt.Sprintf("%s“其它”内容不能超过 %d 个字", prefix, question.OtherMaxLength))
			}
			value.OtherSelected = true
			value.OtherText = text
			return value, true, nil
		}
		optionID := input.OptionIDs[0]
		if !optionExists(question.Options, optionID) {
			return model.AnswerValue{}, false, newValidationError(prefix + "所选选项不存在或已失效")
		}
		value.OptionIDs = []string{optionID}
		return value, true, nil

	case model.QuestionMultiple:
		if input.OtherSelected && !question.AllowOther {
			return model.AnswerValue{}, false, newValidationError(prefix + "该题不支持“其它”选项")
		}
		selected := make(map[string]struct{}, len(input.OptionIDs))
		optionIDs := make([]string, 0, len(input.OptionIDs))
		for _, optionID := range input.OptionIDs {
			if _, exists := selected[optionID]; exists {
				return model.AnswerValue{}, false, newValidationError(prefix + "选项不能重复提交")
			}
			if !optionExists(question.Options, optionID) {
				return model.AnswerValue{}, false, newValidationError(prefix + "所选选项不存在或已失效")
			}
			selected[optionID] = struct{}{}
			optionIDs = append(optionIDs, optionID)
		}
		value := model.AnswerValue{OptionIDs: optionIDs}
		if input.OtherSelected {
			text := strings.TrimSpace(input.OtherText)
			if text == "" {
				return model.AnswerValue{}, false, newValidationError(prefix + "请填写“其它”内容")
			}
			if runeCount(text) > question.OtherMaxLength {
				return model.AnswerValue{}, false, newValidationError(fmt.Sprintf("%s“其它”内容不能超过 %d 个字", prefix, question.OtherMaxLength))
			}
			value.OtherSelected = true
			value.OtherText = text
		}
		total := len(optionIDs) + boolToInt(input.OtherSelected)
		if total == 0 {
			if question.Required {
				return model.AnswerValue{}, false, newValidationError(prefix + "此题为必答题")
			}
			return model.AnswerValue{}, false, nil
		}
		minimum := 0
		if question.Required {
			minimum = 1
		}
		if question.Validation.MinSelected != nil && *question.Validation.MinSelected > minimum {
			minimum = *question.Validation.MinSelected
		}
		if total < minimum {
			return model.AnswerValue{}, false, newValidationError(fmt.Sprintf("%s至少选择 %d 项", prefix, minimum))
		}
		maximum := len(question.Options) + boolToInt(question.AllowOther)
		if question.Validation.MaxSelected != nil && *question.Validation.MaxSelected < maximum {
			maximum = *question.Validation.MaxSelected
		}
		if total > maximum {
			return model.AnswerValue{}, false, newValidationError(fmt.Sprintf("%s最多选择 %d 项", prefix, maximum))
		}
		return value, true, nil

	case model.QuestionText, model.QuestionTextarea:
		text := strings.TrimSpace(input.Text)
		if text == "" {
			if question.Required {
				return model.AnswerValue{}, false, newValidationError(prefix + "此题为必答题")
			}
			return model.AnswerValue{}, false, nil
		}
		length := runeCount(text)
		if question.Validation.MinLength != nil && length < *question.Validation.MinLength {
			return model.AnswerValue{}, false, newValidationError(fmt.Sprintf("%s至少输入 %d 个字", prefix, *question.Validation.MinLength))
		}
		maxLength := 200
		if question.Type == model.QuestionTextarea {
			maxLength = 2000
		}
		if question.Validation.MaxLength != nil {
			maxLength = *question.Validation.MaxLength
		}
		if length > maxLength {
			return model.AnswerValue{}, false, newValidationError(fmt.Sprintf("%s最多输入 %d 个字", prefix, maxLength))
		}
		return model.AnswerValue{Text: text}, true, nil

	case model.QuestionRating:
		if input.Rating == nil {
			if question.Required {
				return model.AnswerValue{}, false, newValidationError(prefix + "此题为必答题")
			}
			return model.AnswerValue{}, false, nil
		}
		rating := *input.Rating
		if rating < 1 || rating > question.RatingScale {
			return model.AnswerValue{}, false, newValidationError(fmt.Sprintf("%s评分必须在 1 到 %d 之间", prefix, question.RatingScale))
		}
		value := rating
		return model.AnswerValue{Rating: &value}, true, nil
	}
	return model.AnswerValue{}, false, newValidationError(prefix + "题目类型不受支持")
}

func optionExists(options []model.Option, id string) bool {
	for _, option := range options {
		if option.ID == id {
			return true
		}
	}
	return false
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
