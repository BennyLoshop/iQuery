package server

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"iquery/internal/model"
)

const (
	defaultThankYouText = "感谢您的参与！"
	defaultOtherMax     = 200
	maxQuestions        = 200
	maxOptions          = 100
)

var questionIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{4,64}$`)

type surveyPayload struct {
	Title       string           `json:"title"`
	Description string           `json:"description"`
	Settings    model.Settings   `json:"settings"`
	Questions   []model.Question `json:"questions"`
}

type validationError struct {
	Code    string
	Message string
}

func (e *validationError) Error() string { return e.Message }

func newValidationError(message string) *validationError {
	return &validationError{Code: "VALIDATION_FAILED", Message: message}
}

func normalizeSurveyPayload(p *surveyPayload) *validationError {
	p.Title = strings.TrimSpace(p.Title)
	p.Description = strings.TrimSpace(p.Description)
	if p.Title == "" {
		return newValidationError("请填写问卷标题")
	}
	if runeCount(p.Title) > 200 {
		return newValidationError("问卷标题不能超过 200 个字")
	}
	if runeCount(p.Description) > 5000 {
		return newValidationError("问卷说明不能超过 5000 个字")
	}

	p.Settings.ThankYouText = strings.TrimSpace(p.Settings.ThankYouText)
	if p.Settings.ThankYouText == "" {
		p.Settings.ThankYouText = defaultThankYouText
	}
	if runeCount(p.Settings.ThankYouText) > 1000 {
		return newValidationError("提交后的提示文字不能超过 1000 个字")
	}
	if p.Settings.StartAt != nil {
		t := p.Settings.StartAt.UTC()
		p.Settings.StartAt = &t
	}
	if p.Settings.EndAt != nil {
		t := p.Settings.EndAt.UTC()
		p.Settings.EndAt = &t
	}
	if p.Settings.StartAt != nil && p.Settings.EndAt != nil && !p.Settings.StartAt.Before(*p.Settings.EndAt) {
		return newValidationError("开始时间必须早于截止时间")
	}

	questions, verr := normalizeQuestions(p.Questions)
	if verr != nil {
		return verr
	}
	p.Questions = questions
	return nil
}

func normalizeQuestions(input []model.Question) ([]model.Question, *validationError) {
	if len(input) > maxQuestions {
		return nil, newValidationError(fmt.Sprintf("问卷最多支持 %d 道题目", maxQuestions))
	}
	out := make([]model.Question, 0, len(input))
	seenQuestions := make(map[string]struct{}, len(input))
	for index := range input {
		q := input[index]
		prefix := fmt.Sprintf("第 %d 题：", index+1)
		q.Type = strings.ToLower(strings.TrimSpace(q.Type))
		q.Title = strings.TrimSpace(q.Title)
		q.Description = strings.TrimSpace(q.Description)
		q.Position = index

		if q.Title == "" {
			return nil, newValidationError(prefix + "请填写题目")
		}
		if runeCount(q.Title) > 500 {
			return nil, newValidationError(prefix + "题目不能超过 500 个字")
		}
		if runeCount(q.Description) > 2000 {
			return nil, newValidationError(prefix + "题目说明不能超过 2000 个字")
		}
		q.ID = strings.TrimSpace(q.ID)
		if q.ID == "" {
			q.ID = model.NewID("q", 8)
		}
		if !questionIDPattern.MatchString(q.ID) {
			return nil, newValidationError(prefix + "题目 ID 格式不正确")
		}
		if _, exists := seenQuestions[q.ID]; exists {
			return nil, newValidationError(prefix + "题目 ID 重复")
		}
		seenQuestions[q.ID] = struct{}{}

		switch q.Type {
		case model.QuestionSingle, model.QuestionMultiple, model.QuestionSelect:
			options, err := normalizeOptions(q.Options, prefix)
			if err != nil {
				return nil, err
			}
			q.Options = options
			q.RatingScale = 0
			q.AllowOther = q.Type != model.QuestionSelect && q.AllowOther
			if q.AllowOther {
				if q.OtherMaxLength == 0 {
					q.OtherMaxLength = defaultOtherMax
				}
				if q.OtherMaxLength < 1 || q.OtherMaxLength > 1000 {
					return nil, newValidationError(prefix + "“其它”内容的最大字数必须在 1 到 1000 之间")
				}
			} else {
				q.OtherMaxLength = 0
			}
			q.Validation.MinLength = nil
			q.Validation.MaxLength = nil
			if q.Type != model.QuestionMultiple {
				q.Validation.MinSelected = nil
				q.Validation.MaxSelected = nil
				break
			}

			capacity := len(q.Options)
			if q.AllowOther {
				capacity++
			}
			if q.Validation.MinSelected != nil {
				if *q.Validation.MinSelected < 0 || *q.Validation.MinSelected > capacity {
					return nil, newValidationError(prefix + "最少选择数量超出可选范围")
				}
				if q.Required && *q.Validation.MinSelected == 0 {
					value := 1
					q.Validation.MinSelected = &value
				}
			}
			if q.Validation.MaxSelected != nil {
				if *q.Validation.MaxSelected < 1 || *q.Validation.MaxSelected > capacity {
					return nil, newValidationError(prefix + "最多选择数量超出可选范围")
				}
			}
			if q.Validation.MinSelected != nil && q.Validation.MaxSelected != nil && *q.Validation.MinSelected > *q.Validation.MaxSelected {
				return nil, newValidationError(prefix + "最少选择数量不能大于最多选择数量")
			}
		case model.QuestionText, model.QuestionTextarea:
			q.Options = []model.Option{}
			q.AllowOther = false
			q.OtherMaxLength = 0
			q.RatingScale = 0
			q.Validation.MinSelected = nil
			q.Validation.MaxSelected = nil
			if q.Validation.MaxLength == nil {
				value := 200
				if q.Type == model.QuestionTextarea {
					value = 2000
				}
				q.Validation.MaxLength = &value
			}
			if *q.Validation.MaxLength < 1 || *q.Validation.MaxLength > 5000 {
				return nil, newValidationError(prefix + "文本最大长度必须在 1 到 5000 之间")
			}
			if q.Validation.MinLength != nil {
				if *q.Validation.MinLength < 0 || *q.Validation.MinLength > *q.Validation.MaxLength {
					return nil, newValidationError(prefix + "文本最小长度必须在 0 到最大长度之间")
				}
			}
		case model.QuestionRating:
			q.Options = []model.Option{}
			q.AllowOther = false
			q.OtherMaxLength = 0
			if q.RatingScale == 0 {
				q.RatingScale = 5
			}
			if q.RatingScale < 3 || q.RatingScale > 10 {
				return nil, newValidationError(prefix + "评分范围必须在 3 到 10 星之间")
			}
			q.Validation = model.Validation{}
		default:
			return nil, newValidationError(prefix + "题型不受支持")
		}
		out = append(out, q)
	}
	return out, nil
}

func normalizeOptions(input []model.Option, prefix string) ([]model.Option, *validationError) {
	if len(input) < 2 {
		return nil, newValidationError(prefix + "选择题至少需要 2 个选项")
	}
	if len(input) > maxOptions {
		return nil, newValidationError(prefix + fmt.Sprintf("选择题最多支持 %d 个选项", maxOptions))
	}
	out := make([]model.Option, 0, len(input))
	seen := make(map[string]struct{}, len(input))
	for index := range input {
		option := input[index]
		option.ID = strings.TrimSpace(option.ID)
		option.Label = strings.TrimSpace(option.Label)
		if option.Label == "" {
			return nil, newValidationError(fmt.Sprintf("%s第 %d 个选项内容不能为空", prefix, index+1))
		}
		if runeCount(option.Label) > 500 {
			return nil, newValidationError(fmt.Sprintf("%s第 %d 个选项不能超过 500 个字", prefix, index+1))
		}
		if option.ID == "" {
			option.ID = model.NewID("o", 6)
		}
		if !questionIDPattern.MatchString(option.ID) {
			return nil, newValidationError(fmt.Sprintf("%s第 %d 个选项 ID 格式不正确", prefix, index+1))
		}
		if _, exists := seen[option.ID]; exists {
			return nil, newValidationError(fmt.Sprintf("%s选项 ID 重复", prefix))
		}
		seen[option.ID] = struct{}{}
		out = append(out, option)
	}
	return out, nil
}

func runeCount(value string) int {
	return len([]rune(value))
}

func truncateRunes(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max])
}

func intPtr(value int) *int { return &value }

func surveyAccepting(s *model.Survey, now time.Time) bool {
	if s.Status != model.SurveyStatusPublished {
		return false
	}
	if s.Settings.StartAt != nil && now.Before(*s.Settings.StartAt) {
		return false
	}
	if s.Settings.EndAt != nil && now.After(*s.Settings.EndAt) {
		return false
	}
	return true
}
