package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"iquery/internal/model"
)

type surveySummaryDTO struct {
	ID                 string         `json:"id"`
	Code               string         `json:"code"`
	Title              string         `json:"title"`
	Status             string         `json:"status"`
	ResponseCount      int64          `json:"responseCount"`
	AcceptingResponses bool           `json:"acceptingResponses"`
	PublishedAt        *time.Time     `json:"publishedAt"`
	ClosedAt           *time.Time     `json:"closedAt"`
	CreatedAt          time.Time      `json:"createdAt"`
	UpdatedAt          time.Time      `json:"updatedAt"`
	Settings           model.Settings `json:"settings"`
}

type surveyDetailDTO struct {
	ID                 string           `json:"id"`
	Code               string           `json:"code"`
	Title              string           `json:"title"`
	Description        string           `json:"description"`
	Status             string           `json:"status"`
	Settings           model.Settings   `json:"settings"`
	Questions          []model.Question `json:"questions"`
	ResponseCount      int64            `json:"responseCount"`
	AcceptingResponses bool             `json:"acceptingResponses"`
	PublishedAt        *time.Time       `json:"publishedAt"`
	ClosedAt           *time.Time       `json:"closedAt"`
	CreatedAt          time.Time        `json:"createdAt"`
	UpdatedAt          time.Time        `json:"updatedAt"`
}

func (a *App) handleListSurveys(c *gin.Context) {
	var surveys []model.Survey
	if err := a.db.Order("updated_at DESC").Find(&surveys).Error; err != nil {
		a.internalError(c, err)
		return
	}
	var countRows []struct {
		SurveyID string
		Count    int64
	}
	if err := a.db.Model(&model.Submission{}).
		Select("survey_id, COUNT(*) AS count").
		Group("survey_id").
		Scan(&countRows).Error; err != nil {
		a.internalError(c, err)
		return
	}
	counts := make(map[string]int64, len(countRows))
	for _, row := range countRows {
		counts[row.SurveyID] = row.Count
	}
	now := time.Now().UTC()
	items := make([]surveySummaryDTO, 0, len(surveys))
	for i := range surveys {
		s := &surveys[i]
		items = append(items, surveySummaryDTO{
			ID:                 s.ID,
			Code:               s.Code,
			Title:              s.Title,
			Status:             s.Status,
			ResponseCount:      counts[s.ID],
			AcceptingResponses: surveyAccepting(s, now),
			PublishedAt:        s.PublishedAt,
			ClosedAt:           s.ClosedAt,
			CreatedAt:          s.CreatedAt,
			UpdatedAt:          s.UpdatedAt,
			Settings:           s.Settings,
		})
	}
	a.writeData(c, http.StatusOK, gin.H{"items": items})
}

func (a *App) handleCreateSurvey(c *gin.Context) {
	view, _ := currentSession(c)
	var payload surveyPayload
	if !a.decodeBody(c, &payload) {
		return
	}
	payload.Title = strings.TrimSpace(payload.Title)
	if payload.Title == "" {
		payload.Title = "未命名问卷"
	}
	if verr := normalizeSurveyPayload(&payload); verr != nil {
		a.apiError(c, http.StatusBadRequest, verr.Code, verr.Message)
		return
	}
	now := time.Now().UTC()
	code, err := a.newSurveyCode()
	if err != nil {
		a.internalError(c, err)
		return
	}
	survey := model.Survey{
		ID:          model.NewID("srv", 10),
		Code:        code,
		Title:       payload.Title,
		Description: payload.Description,
		Status:      model.SurveyStatusDraft,
		Settings:    payload.Settings,
		CreatedBy:   view.Username,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	for i := range payload.Questions {
		payload.Questions[i].SurveyID = survey.ID
		payload.Questions[i].CreatedAt = now
		payload.Questions[i].UpdatedAt = now
	}
	err = a.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&survey).Error; err != nil {
			return err
		}
		if len(payload.Questions) > 0 {
			if err := tx.Create(&payload.Questions).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		a.internalError(c, err)
		return
	}
	a.writeData(c, http.StatusCreated, detailFrom(&survey, payload.Questions, 0, now))
}

func (a *App) handleGetSurvey(c *gin.Context) {
	survey, questions, count, err := a.loadSurvey(c.Param("id"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		a.apiError(c, http.StatusNotFound, "SURVEY_NOT_FOUND", "问卷不存在")
		return
	}
	if err != nil {
		a.internalError(c, err)
		return
	}
	a.writeData(c, http.StatusOK, detailFrom(survey, questions, count, time.Now().UTC()))
}

func (a *App) handleUpdateSurvey(c *gin.Context) {
	current, existingQuestions, _, err := a.loadSurvey(c.Param("id"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		a.apiError(c, http.StatusNotFound, "SURVEY_NOT_FOUND", "问卷不存在")
		return
	}
	if err != nil {
		a.internalError(c, err)
		return
	}
	var payload surveyPayload
	if !a.decodeBody(c, &payload) {
		return
	}
	if verr := normalizeSurveyPayload(&payload); verr != nil {
		a.apiError(c, http.StatusBadRequest, verr.Code, verr.Message)
		return
	}
	now := time.Now().UTC()
	if current.Status == model.SurveyStatusPublished && payload.Settings.EndAt != nil && !payload.Settings.EndAt.After(now) {
		a.apiError(c, http.StatusBadRequest, "VALIDATION_FAILED", "截止时间必须晚于当前时间")
		return
	}

	var responseCount int64
	var saved model.Survey
	var finalQuestions []model.Question
	err = a.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("survey_id = ?", current.ID).Order("position ASC").Find(&existingQuestions).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.Submission{}).Where("survey_id = ?", current.ID).Count(&responseCount).Error; err != nil {
			return err
		}
		if responseCount > 0 && !questionsEqual(existingQuestions, payload.Questions) {
			return errSurveyLocked
		}
		saved = *current
		saved.Title = payload.Title
		saved.Description = payload.Description
		saved.Settings = payload.Settings
		saved.UpdatedAt = now
		if err := tx.Save(&saved).Error; err != nil {
			return err
		}
		if responseCount == 0 {
			if err := tx.Where("survey_id = ?", current.ID).Delete(&model.Question{}).Error; err != nil {
				return err
			}
			finalQuestions = payload.Questions
			for i := range finalQuestions {
				finalQuestions[i].SurveyID = current.ID
				finalQuestions[i].CreatedAt = now
				finalQuestions[i].UpdatedAt = now
			}
			if len(finalQuestions) > 0 {
				if err := tx.Create(&finalQuestions).Error; err != nil {
					return err
				}
			}
		} else {
			finalQuestions = existingQuestions
		}
		return nil
	})
	if errors.Is(err, errSurveyLocked) {
		a.apiError(c, http.StatusConflict, "SURVEY_LOCKED", "该问卷已有答卷，题目结构已锁定；可修改标题、说明和设置，或复制问卷后再改题")
		return
	}
	if err != nil {
		a.internalError(c, err)
		return
	}
	if finalQuestions == nil {
		finalQuestions = []model.Question{}
	}
	a.writeData(c, http.StatusOK, detailFrom(&saved, finalQuestions, responseCount, now))
}

var errSurveyLocked = errors.New("survey locked")

func questionsEqual(a, b []model.Question) bool {
	left, err1 := json.Marshal(a)
	right, err2 := json.Marshal(b)
	if err1 != nil || err2 != nil {
		return false
	}
	return bytes.Equal(left, right)
}

func (a *App) handleDeleteSurvey(c *gin.Context) {
	err := a.db.Transaction(func(tx *gorm.DB) error {
		var survey model.Survey
		if err := tx.First(&survey, "id = ?", c.Param("id")).Error; err != nil {
			return err
		}
		if survey.Status != model.SurveyStatusDraft {
			return errSurveyNotDraft
		}
		var count int64
		if err := tx.Model(&model.Submission{}).Where("survey_id = ?", survey.ID).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return errSurveyHasResponses
		}
		if err := tx.Where("survey_id = ?", survey.ID).Delete(&model.Question{}).Error; err != nil {
			return err
		}
		return tx.Delete(&survey).Error
	})
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		a.apiError(c, http.StatusNotFound, "SURVEY_NOT_FOUND", "问卷不存在")
	case errors.Is(err, errSurveyNotDraft):
		a.apiError(c, http.StatusConflict, "SURVEY_NOT_DRAFT", "只有草稿问卷可以删除；已发布问卷请先关闭")
	case errors.Is(err, errSurveyHasResponses):
		a.apiError(c, http.StatusConflict, "SURVEY_HAS_RESPONSES", "已有答卷的问卷不能删除")
	case err != nil:
		a.internalError(c, err)
	default:
		a.writeData(c, http.StatusOK, gin.H{"ok": true})
	}
}

var (
	errSurveyNotDraft     = errors.New("survey is not draft")
	errSurveyHasResponses = errors.New("survey has responses")
)

func (a *App) handlePublishSurvey(c *gin.Context) {
	current, questions, count, err := a.loadSurvey(c.Param("id"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		a.apiError(c, http.StatusNotFound, "SURVEY_NOT_FOUND", "问卷不存在")
		return
	}
	if err != nil {
		a.internalError(c, err)
		return
	}
	now := time.Now().UTC()
	if current.Status == model.SurveyStatusPublished {
		a.writeData(c, http.StatusOK, detailFrom(current, questions, count, now))
		return
	}
	if current.Status != model.SurveyStatusDraft {
		a.apiError(c, http.StatusConflict, "INVALID_STATUS", "已关闭的问卷请使用“重新开放”")
		return
	}
	if len(questions) == 0 {
		a.apiError(c, http.StatusBadRequest, "VALIDATION_FAILED", "至少添加一道题目后才能发布")
		return
	}
	payload := surveyPayload{
		Title:       current.Title,
		Description: current.Description,
		Settings:    current.Settings,
		Questions:   questions,
	}
	if verr := normalizeSurveyPayload(&payload); verr != nil {
		a.apiError(c, http.StatusBadRequest, verr.Code, verr.Message)
		return
	}
	if payload.Settings.EndAt != nil && !payload.Settings.EndAt.After(now) {
		a.apiError(c, http.StatusBadRequest, "VALIDATION_FAILED", "截止时间必须晚于当前时间")
		return
	}
	current.Status = model.SurveyStatusPublished
	current.PublishedAt = &now
	current.ClosedAt = nil
	current.UpdatedAt = now
	if err := a.db.Save(current).Error; err != nil {
		a.internalError(c, err)
		return
	}
	a.writeData(c, http.StatusOK, detailFrom(current, questions, count, now))
}

func (a *App) handleCloseSurvey(c *gin.Context) {
	current, questions, count, err := a.loadSurvey(c.Param("id"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		a.apiError(c, http.StatusNotFound, "SURVEY_NOT_FOUND", "问卷不存在")
		return
	}
	if err != nil {
		a.internalError(c, err)
		return
	}
	now := time.Now().UTC()
	if current.Status == model.SurveyStatusDraft {
		a.apiError(c, http.StatusConflict, "INVALID_STATUS", "草稿尚未发布，不能关闭")
		return
	}
	if current.Status == model.SurveyStatusPublished {
		current.Status = model.SurveyStatusClosed
		current.ClosedAt = &now
		current.UpdatedAt = now
		if err := a.db.Save(current).Error; err != nil {
			a.internalError(c, err)
			return
		}
	}
	a.writeData(c, http.StatusOK, detailFrom(current, questions, count, now))
}

func (a *App) handleReopenSurvey(c *gin.Context) {
	current, questions, count, err := a.loadSurvey(c.Param("id"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		a.apiError(c, http.StatusNotFound, "SURVEY_NOT_FOUND", "问卷不存在")
		return
	}
	if err != nil {
		a.internalError(c, err)
		return
	}
	now := time.Now().UTC()
	if current.Status == model.SurveyStatusDraft {
		a.apiError(c, http.StatusConflict, "INVALID_STATUS", "草稿问卷无需重新开放")
		return
	}
	if current.Status == model.SurveyStatusClosed {
		if current.Settings.EndAt != nil && !current.Settings.EndAt.After(now) {
			a.apiError(c, http.StatusBadRequest, "VALIDATION_FAILED", "截止时间已过，请先修改截止时间再重新开放")
			return
		}
		current.Status = model.SurveyStatusPublished
		current.ClosedAt = nil
		current.UpdatedAt = now
		if current.PublishedAt == nil {
			current.PublishedAt = &now
		}
		if err := a.db.Save(current).Error; err != nil {
			a.internalError(c, err)
			return
		}
	}
	a.writeData(c, http.StatusOK, detailFrom(current, questions, count, now))
}

func (a *App) handleDuplicateSurvey(c *gin.Context) {
	view, _ := currentSession(c)
	original, questions, _, err := a.loadSurvey(c.Param("id"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		a.apiError(c, http.StatusNotFound, "SURVEY_NOT_FOUND", "问卷不存在")
		return
	}
	if err != nil {
		a.internalError(c, err)
		return
	}
	code, err := a.newSurveyCode()
	if err != nil {
		a.internalError(c, err)
		return
	}
	now := time.Now().UTC()
	settings := original.Settings
	settings.StartAt = nil
	settings.EndAt = nil
	copySurvey := model.Survey{
		ID:          model.NewID("srv", 10),
		Code:        code,
		Title:       truncateRunes(original.Title, 197) + "（副本）",
		Description: original.Description,
		Status:      model.SurveyStatusDraft,
		Settings:    settings,
		CreatedBy:   view.Username,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	copiedQuestions := make([]model.Question, 0, len(questions))
	for i := range questions {
		q := questions[i]
		q.ID = model.NewID("q", 8)
		q.SurveyID = copySurvey.ID
		q.CreatedAt = now
		q.UpdatedAt = now
		options := make([]model.Option, 0, len(q.Options))
		for _, option := range q.Options {
			options = append(options, model.Option{ID: model.NewID("o", 6), Label: option.Label})
		}
		q.Options = options
		copiedQuestions = append(copiedQuestions, q)
	}
	err = a.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&copySurvey).Error; err != nil {
			return err
		}
		if len(copiedQuestions) > 0 {
			if err := tx.Create(&copiedQuestions).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		a.internalError(c, err)
		return
	}
	a.writeData(c, http.StatusCreated, detailFrom(&copySurvey, copiedQuestions, 0, now))
}

func (a *App) loadSurvey(id string) (*model.Survey, []model.Question, int64, error) {
	var survey model.Survey
	if err := a.db.First(&survey, "id = ?", id).Error; err != nil {
		return nil, nil, 0, err
	}
	questions := make([]model.Question, 0)
	if err := a.db.Where("survey_id = ?", survey.ID).Order("position ASC").Find(&questions).Error; err != nil {
		return nil, nil, 0, err
	}
	var count int64
	if err := a.db.Model(&model.Submission{}).Where("survey_id = ?", survey.ID).Count(&count).Error; err != nil {
		return nil, nil, 0, err
	}
	return &survey, questions, count, nil
}

func detailFrom(s *model.Survey, questions []model.Question, count int64, now time.Time) surveyDetailDTO {
	if questions == nil {
		questions = []model.Question{}
	}
	return surveyDetailDTO{
		ID:                 s.ID,
		Code:               s.Code,
		Title:              s.Title,
		Description:        s.Description,
		Status:             s.Status,
		Settings:           s.Settings,
		Questions:          questions,
		ResponseCount:      count,
		AcceptingResponses: surveyAccepting(s, now),
		PublishedAt:        s.PublishedAt,
		ClosedAt:           s.ClosedAt,
		CreatedAt:          s.CreatedAt,
		UpdatedAt:          s.UpdatedAt,
	}
}

func (a *App) newSurveyCode() (string, error) {
	for attempt := 0; attempt < 20; attempt++ {
		code, err := model.NewSurveyCode()
		if err != nil {
			return "", err
		}
		var count int64
		if err := a.db.Model(&model.Survey{}).Where("code = ?", code).Count(&count).Error; err != nil {
			return "", err
		}
		if count == 0 {
			return code, nil
		}
	}
	return "", errors.New("无法生成唯一的问卷链接")
}

func (a *App) internalError(c *gin.Context, err error) {
	log.Printf("内部错误 requestId=%s path=%s: %v", c.GetString(ctxRequestID), c.Request.URL.Path, err)
	a.apiError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误，请稍后重试")
}
