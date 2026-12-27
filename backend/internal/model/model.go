package model

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

const (
	SurveyStatusDraft     = "draft"
	SurveyStatusPublished = "published"
	SurveyStatusClosed    = "closed"

	QuestionSingle   = "single"
	QuestionMultiple = "multiple"
	QuestionSelect   = "select"
	QuestionText     = "text"
	QuestionTextarea = "textarea"
	QuestionRating   = "rating"
)

type Survey struct {
	ID          string     `gorm:"primaryKey;size:64" json:"id"`
	Code        string     `gorm:"uniqueIndex;size:32;not null" json:"code"`
	Title       string     `gorm:"size:255;not null" json:"title"`
	Description string     `gorm:"type:text" json:"description"`
	Status      string     `gorm:"index;size:16;not null" json:"status"`
	Settings    Settings   `gorm:"serializer:json" json:"settings"`
	CreatedBy   string     `gorm:"size:64" json:"-"`
	PublishedAt *time.Time `json:"publishedAt"`
	ClosedAt    *time.Time `json:"closedAt"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

func (Survey) TableName() string { return "surveys" }

type Settings struct {
	ThankYouText string     `json:"thankYouText"`
	StartAt      *time.Time `json:"startAt"`
	EndAt        *time.Time `json:"endAt"`
}

type Option struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type Validation struct {
	MinSelected *int `json:"minSelected"`
	MaxSelected *int `json:"maxSelected"`
	MinLength   *int `json:"minLength"`
	MaxLength   *int `json:"maxLength"`
}

type Question struct {
	ID             string     `gorm:"primaryKey;size:64" json:"id"`
	SurveyID       string     `gorm:"index;size:64;not null" json:"-"`
	Type           string     `gorm:"size:32;not null" json:"type"`
	Title          string     `gorm:"type:text;not null" json:"title"`
	Description    string     `gorm:"type:text" json:"description"`
	Required       bool       `json:"required"`
	Position       int        `gorm:"not null" json:"position"`
	Options        []Option   `gorm:"serializer:json" json:"options"`
	AllowOther     bool       `json:"allowOther"`
	OtherMaxLength int        `json:"otherMaxLength"`
	RatingScale    int        `json:"ratingScale"`
	Validation     Validation `gorm:"serializer:json" json:"validation"`
	CreatedAt      time.Time  `json:"-"`
	UpdatedAt      time.Time  `json:"-"`
}

func (Question) TableName() string { return "questions" }

type Submission struct {
	ID          string    `gorm:"primaryKey;size:64" json:"id"`
	SurveyID    string    `gorm:"index;size:64;not null" json:"surveyId"`
	SubmittedAt time.Time `gorm:"index;not null" json:"submittedAt"`
	DurationMs  int64     `json:"durationMs"`
	IPHash      string    `gorm:"size:64" json:"-"`
	UserAgent   string    `gorm:"size:512" json:"-"`
}

func (Submission) TableName() string { return "submissions" }

type Answer struct {
	SubmissionID string      `gorm:"primaryKey;size:64" json:"submissionId"`
	QuestionID   string      `gorm:"primaryKey;index;size:64" json:"questionId"`
	Value        AnswerValue `gorm:"serializer:json" json:"value"`
}

func (Answer) TableName() string { return "answers" }

type AnswerValue struct {
	OptionIDs     []string `json:"optionIds,omitempty"`
	Text          string   `json:"text,omitempty"`
	Rating        *int     `json:"rating,omitempty"`
	OtherSelected bool     `json:"otherSelected,omitempty"`
	OtherText     string   `json:"otherText,omitempty"`
}

type AnswerInput struct {
	QuestionID    string   `json:"questionId"`
	OptionIDs     []string `json:"optionIds"`
	Text          string   `json:"text"`
	Rating        *int     `json:"rating"`
	OtherSelected bool     `json:"otherSelected"`
	OtherText     string   `json:"otherText"`
}

func (v AnswerValue) IsEmpty() bool {
	return len(v.OptionIDs) == 0 && v.Text == "" && v.Rating == nil && !v.OtherSelected && v.OtherText == ""
}

const surveyCodeAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"

func NewSurveyCode() (string, error) {
	const length = 8
	buf := make([]byte, length)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	out := make([]byte, length)
	for i, b := range buf {
		out[i] = surveyCodeAlphabet[int(b)%len(surveyCodeAlphabet)]
	}
	return string(out), nil
}

func NewID(prefix string, randomBytes int) string {
	buf := make([]byte, randomBytes)
	if _, err := rand.Read(buf); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return prefix + "_" + hex.EncodeToString(buf)
}
