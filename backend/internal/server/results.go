package server

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"iquery/internal/model"
)

type optionStatDTO struct {
	OptionID string  `json:"optionId"`
	Label    string  `json:"label"`
	Count    int     `json:"count"`
	Percent  float64 `json:"percent"`
}

type otherAnswerDTO struct {
	Text  string `json:"text"`
	Count int    `json:"count"`
}

type ratingStatDTO struct {
	Score   int     `json:"score"`
	Count   int     `json:"count"`
	Percent float64 `json:"percent"`
}

type questionSummaryDTO struct {
	QuestionID    string           `json:"questionId"`
	Type          string           `json:"type"`
	Title         string           `json:"title"`
	AnsweredCount int              `json:"answeredCount"`
	Options       []optionStatDTO  `json:"options"`
	OtherCount    int              `json:"otherCount"`
	OtherPercent  float64          `json:"otherPercent"`
	OtherAnswers  []otherAnswerDTO `json:"otherAnswers"`
	RatingCounts  []ratingStatDTO  `json:"ratingCounts"`
	RatingAverage *float64         `json:"ratingAverage"`
	TextAnswers   []string         `json:"textAnswers"`
	TextTotal     int              `json:"textTotal"`
	Truncated     bool             `json:"truncated"`
}

type summaryDTO struct {
	SurveyID      string               `json:"surveyId"`
	ResponseCount int64                `json:"responseCount"`
	Questions     []questionSummaryDTO `json:"questions"`
}

type answerDTO struct {
	QuestionID string            `json:"questionId"`
	Value      model.AnswerValue `json:"value"`
}

type submissionItemDTO struct {
	ID          string      `json:"id"`
	SubmittedAt time.Time   `json:"submittedAt"`
	DurationMs  int64       `json:"durationMs"`
	Answers     []answerDTO `json:"answers"`
}

type submissionListDTO struct {
	Items    []submissionItemDTO `json:"items"`
	Total    int64               `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"pageSize"`
}

const textAnswerPreviewLimit = 10

func (a *App) handleResultsSummary(c *gin.Context) {
	survey, questions, count, err := a.loadSurvey(c.Param("id"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		a.apiError(c, http.StatusNotFound, "SURVEY_NOT_FOUND", "问卷不存在")
		return
	}
	if err != nil {
		a.internalError(c, err)
		return
	}
	var submissions []model.Submission
	if err := a.db.Select("id", "submitted_at").Where("survey_id = ?", survey.ID).
		Order("submitted_at DESC, id DESC").Find(&submissions).Error; err != nil {
		a.internalError(c, err)
		return
	}
	allAnswers, err := a.answersForSubmissions(submissionIDs(submissions))
	if err != nil {
		a.internalError(c, err)
		return
	}
	bySubmission := make(map[string]map[string]model.AnswerValue, len(submissions))
	for _, submission := range submissions {
		bySubmission[submission.ID] = make(map[string]model.AnswerValue)
	}
	for _, answer := range allAnswers {
		if bucket, ok := bySubmission[answer.SubmissionID]; ok {
			bucket[answer.QuestionID] = answer.Value
		}
	}

	summaries := make([]questionSummaryDTO, 0, len(questions))
	for _, question := range questions {
		summary := questionSummaryDTO{
			QuestionID:   question.ID,
			Type:         question.Type,
			Title:        question.Title,
			Options:      make([]optionStatDTO, 0),
			OtherAnswers: make([]otherAnswerDTO, 0),
			RatingCounts: make([]ratingStatDTO, 0),
			TextAnswers:  make([]string, 0),
		}
		optionCounts := make(map[string]int, len(question.Options))
		otherTexts := make(map[string]int)
		ratingCounts := make(map[int]int)
		ratingSum := 0
		for _, submission := range submissions {
			value, answered := bySubmission[submission.ID][question.ID]
			if !answered {
				continue
			}
			summary.AnsweredCount++
			switch question.Type {
			case model.QuestionSingle, model.QuestionMultiple, model.QuestionSelect:
				for _, optionID := range value.OptionIDs {
					optionCounts[optionID]++
				}
				if value.OtherSelected {
					summary.OtherCount++
					otherTexts[value.OtherText]++
				}
			case model.QuestionRating:
				if value.Rating != nil {
					ratingCounts[*value.Rating]++
					ratingSum += *value.Rating
				}
			case model.QuestionText, model.QuestionTextarea:
				summary.TextTotal++
				if len(summary.TextAnswers) < textAnswerPreviewLimit {
					summary.TextAnswers = append(summary.TextAnswers, value.Text)
				}
			}
		}
		summary.Truncated = summary.TextTotal > len(summary.TextAnswers)
		switch question.Type {
		case model.QuestionSingle, model.QuestionMultiple, model.QuestionSelect:
			for _, option := range question.Options {
				count := optionCounts[option.ID]
				summary.Options = append(summary.Options, optionStatDTO{
					OptionID: option.ID,
					Label:    option.Label,
					Count:    count,
					Percent:  percent(count, summary.AnsweredCount),
				})
			}
			summary.OtherPercent = percent(summary.OtherCount, summary.AnsweredCount)
			type textCount struct {
				text  string
				count int
			}
			grouped := make([]textCount, 0, len(otherTexts))
			for text, count := range otherTexts {
				grouped = append(grouped, textCount{text: text, count: count})
			}
			sort.Slice(grouped, func(i, j int) bool {
				if grouped[i].count == grouped[j].count {
					return grouped[i].text < grouped[j].text
				}
				return grouped[i].count > grouped[j].count
			})
			for _, item := range grouped {
				summary.OtherAnswers = append(summary.OtherAnswers, otherAnswerDTO{Text: item.text, Count: item.count})
			}
		case model.QuestionRating:
			for score := 1; score <= question.RatingScale; score++ {
				count := ratingCounts[score]
				summary.RatingCounts = append(summary.RatingCounts, ratingStatDTO{
					Score:   score,
					Count:   count,
					Percent: percent(count, summary.AnsweredCount),
				})
			}
			if summary.AnsweredCount > 0 {
				average := math.Round((float64(ratingSum)/float64(summary.AnsweredCount))*100) / 100
				summary.RatingAverage = &average
			}
		}
		summaries = append(summaries, summary)
	}
	a.writeData(c, http.StatusOK, summaryDTO{
		SurveyID:      survey.ID,
		ResponseCount: count,
		Questions:     summaries,
	})
}

func (a *App) handleResultsSubmissions(c *gin.Context) {
	survey, _, _, err := a.loadSurvey(c.Param("id"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		a.apiError(c, http.StatusNotFound, "SURVEY_NOT_FOUND", "问卷不存在")
		return
	}
	if err != nil {
		a.internalError(c, err)
		return
	}
	page := 1
	pageSize := 10
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			a.apiError(c, http.StatusBadRequest, "INVALID_REQUEST", "页码参数不正确")
			return
		}
		page = parsed
	}
	if raw := strings.TrimSpace(c.Query("pageSize")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 100 {
			a.apiError(c, http.StatusBadRequest, "INVALID_REQUEST", "每页数量必须在 1 到 100 之间")
			return
		}
		pageSize = parsed
	}

	var total int64
	if err := a.db.Model(&model.Submission{}).Where("survey_id = ?", survey.ID).Count(&total).Error; err != nil {
		a.internalError(c, err)
		return
	}
	var submissions []model.Submission
	if err := a.db.Where("survey_id = ?", survey.ID).
		Order("submitted_at DESC, id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&submissions).Error; err != nil {
		a.internalError(c, err)
		return
	}
	answers, err := a.answersForSubmissions(submissionIDs(submissions))
	if err != nil {
		a.internalError(c, err)
		return
	}
	positions := make(map[string]int)
	var questions []model.Question
	if err := a.db.Select("id", "position").Where("survey_id = ?", survey.ID).Find(&questions).Error; err != nil {
		a.internalError(c, err)
		return
	}
	for _, question := range questions {
		positions[question.ID] = question.Position
	}
	items := buildSubmissionItems(submissions, answers, positions)
	a.writeData(c, http.StatusOK, submissionListDTO{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (a *App) handleResultsSubmissionDetail(c *gin.Context) {
	var submission model.Submission
	if err := a.db.First(&submission, "id = ? AND survey_id = ?", c.Param("submissionId"), c.Param("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			a.apiError(c, http.StatusNotFound, "SUBMISSION_NOT_FOUND", "答卷不存在")
		} else {
			a.internalError(c, err)
		}
		return
	}
	answers, err := a.answersForSubmissions([]string{submission.ID})
	if err != nil {
		a.internalError(c, err)
		return
	}
	var questions []model.Question
	if err := a.db.Select("id", "position").Where("survey_id = ?", submission.SurveyID).Find(&questions).Error; err != nil {
		a.internalError(c, err)
		return
	}
	positions := make(map[string]int, len(questions))
	for _, question := range questions {
		positions[question.ID] = question.Position
	}
	items := buildSubmissionItems([]model.Submission{submission}, answers, positions)
	if len(items) == 0 {
		a.apiError(c, http.StatusNotFound, "SUBMISSION_NOT_FOUND", "答卷不存在")
		return
	}
	a.writeData(c, http.StatusOK, items[0])
}

func (a *App) answersForSubmissions(ids []string) ([]model.Answer, error) {
	if len(ids) == 0 {
		return []model.Answer{}, nil
	}
	var answers []model.Answer
	if err := a.db.Where("submission_id IN ?", ids).Find(&answers).Error; err != nil {
		return nil, err
	}
	return answers, nil
}

func submissionIDs(submissions []model.Submission) []string {
	ids := make([]string, 0, len(submissions))
	for _, submission := range submissions {
		ids = append(ids, submission.ID)
	}
	return ids
}

func buildSubmissionItems(submissions []model.Submission, answers []model.Answer, positions map[string]int) []submissionItemDTO {
	grouped := make(map[string][]answerDTO, len(submissions))
	for _, answer := range answers {
		grouped[answer.SubmissionID] = append(grouped[answer.SubmissionID], answerDTO{
			QuestionID: answer.QuestionID,
			Value:      answer.Value,
		})
	}
	items := make([]submissionItemDTO, 0, len(submissions))
	for _, submission := range submissions {
		answerList := grouped[submission.ID]
		if answerList == nil {
			answerList = []answerDTO{}
		}
		sort.SliceStable(answerList, func(i, j int) bool {
			left, leftOK := positions[answerList[i].QuestionID]
			right, rightOK := positions[answerList[j].QuestionID]
			if !leftOK {
				left = math.MaxInt
			}
			if !rightOK {
				right = math.MaxInt
			}
			return left < right
		})
		items = append(items, submissionItemDTO{
			ID:          submission.ID,
			SubmittedAt: submission.SubmittedAt,
			DurationMs:  submission.DurationMs,
			Answers:     answerList,
		})
	}
	return items
}

func percent(count, total int) float64 {
	if total <= 0 {
		return 0
	}
	return math.Round((float64(count)/float64(total))*1000) / 10
}

func (a *App) handleExportCSV(c *gin.Context) {
	format := strings.ToLower(strings.TrimSpace(c.DefaultQuery("format", "csv")))
	if format != "csv" {
		a.apiError(c, http.StatusBadRequest, "UNSUPPORTED_FORMAT", "目前仅支持导出 CSV")
		return
	}
	survey, questions, _, err := a.loadSurvey(c.Param("id"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		a.apiError(c, http.StatusNotFound, "SURVEY_NOT_FOUND", "问卷不存在")
		return
	}
	if err != nil {
		a.internalError(c, err)
		return
	}
	var submissions []model.Submission
	if err := a.db.Where("survey_id = ?", survey.ID).Order("submitted_at ASC, id ASC").Find(&submissions).Error; err != nil {
		a.internalError(c, err)
		return
	}
	answers, err := a.answersForSubmissions(submissionIDs(submissions))
	if err != nil {
		a.internalError(c, err)
		return
	}
	answerMap := make(map[string]map[string]model.AnswerValue, len(submissions))
	for _, sub := range submissions {
		answerMap[sub.ID] = make(map[string]model.AnswerValue)
	}
	for _, answer := range answers {
		if bucket, ok := answerMap[answer.SubmissionID]; ok {
			bucket[answer.QuestionID] = answer.Value
		}
	}

	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF")
	writer := csv.NewWriter(&buf)
	header := []string{"提交编号", "提交时间（UTC+8）", "填写耗时（秒）"}
	for _, question := range questions {
		header = append(header, question.Title)
	}
	if err := writer.Write(header); err != nil {
		a.internalError(c, err)
		return
	}
	chinaZone := time.FixedZone("UTC+8", 8*60*60)
	for _, submission := range submissions {
		row := []string{
			submission.ID,
			submission.SubmittedAt.In(chinaZone).Format("2006-01-02 15:04:05"),
			fmt.Sprintf("%.1f", float64(submission.DurationMs)/1000),
		}
		for _, question := range questions {
			value, ok := answerMap[submission.ID][question.ID]
			if !ok {
				row = append(row, "")
				continue
			}
			row = append(row, formatAnswerForCSV(question, value))
		}
		if err := writer.Write(row); err != nil {
			a.internalError(c, err)
			return
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		a.internalError(c, err)
		return
	}

	filename := "survey-" + survey.Code + ".csv"
	utf8Filename := url.PathEscape(survey.Title + ".csv")
	headers := http.Header{}
	headers.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`, filename, utf8Filename))
	a.writeSigned(c, http.StatusOK, "text/csv; charset=utf-8", buf.Bytes(), headers)
}

func formatAnswerForCSV(question model.Question, value model.AnswerValue) string {
	switch question.Type {
	case model.QuestionSingle, model.QuestionSelect, model.QuestionMultiple:
		labels := make([]string, 0, len(value.OptionIDs)+1)
		for _, option := range question.Options {
			for _, optionID := range value.OptionIDs {
				if option.ID == optionID {
					labels = append(labels, option.Label)
					break
				}
			}
		}
		if value.OtherSelected {
			labels = append(labels, "其它："+value.OtherText)
		}
		return strings.Join(labels, "; ")
	case model.QuestionText, model.QuestionTextarea:
		return value.Text
	case model.QuestionRating:
		if value.Rating == nil {
			return ""
		}
		return strconv.Itoa(*value.Rating)
	}
	return ""
}
