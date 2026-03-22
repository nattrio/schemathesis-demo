package todo

import (
	"encoding/json"
	"errors"
	"html"
	"regexp"
)

var scriptTagRegex = regexp.MustCompile(`(?i)<script|javascript:|on\w+=`)

var (
	ErrEmptyTitle    = errors.New("title cannot be empty")
	ErrInvalidTitle  = errors.New("title contains invalid content")
	ErrNullBody      = errors.New("body cannot be null")
	ErrNullCompleted = errors.New("completed cannot be null")
)

func ValidateCreateInput(raw json.RawMessage) (*CreateTodoInput, error) {
	if string(raw) == "null" {
		return nil, ErrNullBody
	}

	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, errors.New("Invalid JSON")
	}

	if val, exists := obj["completed"]; exists && val == nil {
		return nil, ErrNullCompleted
	}

	var input CreateTodoInput
	if err := json.Unmarshal(raw, &input); err != nil {
		return nil, err
	}

	if err := ValidateTitle(input.Title); err != nil {
		return nil, err
	}

	return &input, nil
}

func ValidateUpdateInput(raw json.RawMessage) (*UpdateTodoInput, error) {
	if string(raw) == "null" {
		return nil, ErrNullBody
	}

	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, errors.New("Invalid JSON")
	}

	if val, exists := obj["completed"]; exists && val == nil {
		return nil, ErrNullCompleted
	}

	var input UpdateTodoInput
	if err := json.Unmarshal(raw, &input); err != nil {
		return nil, err
	}

	if input.Title != nil {
		if err := ValidateTitle(*input.Title); err != nil {
			return nil, err
		}
	}

	return &input, nil
}

func ValidateTitle(title string) error {
	if title == "" {
		return ErrEmptyTitle
	}
	if scriptTagRegex.MatchString(title) {
		return ErrInvalidTitle
	}
	return nil
}

func SanitizeString(s string) string {
	return html.EscapeString(s)
}

func SanitizeTodo(t *Todo) *Todo {
	return &Todo{
		ID:        t.ID,
		Title:     SanitizeString(t.Title),
		Completed: t.Completed,
		CreatedAt: t.CreatedAt,
	}
}

func SanitizeTodoSlice(todos []Todo) []Todo {
	result := make([]Todo, len(todos))
	for i, t := range todos {
		result[i] = *SanitizeTodo(&t)
	}
	return result
}
