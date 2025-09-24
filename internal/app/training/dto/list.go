package dto

import "strconv"

type TrainingListRequest struct {
	Page   int    `query:"page" validate:"min=1"`
	Limit  int    `query:"limit" validate:"min=1,max=100"`
	Sort   string `query:"sort" validate:"oneof=name.asc name.desc level.asc level.desc created_at.asc created_at.desc"`
	Search string `query:"search"`
}

type SortField string
type SortDirection string

const (
	SortFieldName      SortField = "name"
	SortFieldLevel     SortField = "level"
	SortFieldCreatedAt SortField = "created_at"

	SortDirectionAsc  SortDirection = "asc"
	SortDirectionDesc SortDirection = "desc"
)

type SortOption struct {
	Field     SortField
	Direction SortDirection
}

func (r *TrainingListRequest) GetPage() int {
	if r.Page <= 0 {
		return 1
	}
	return r.Page
}

func (r *TrainingListRequest) GetLimit() int {
	if r.Limit <= 0 {
		return 10
	}
	if r.Limit > 100 {
		return 100
	}
	return r.Limit
}

func (r *TrainingListRequest) GetSort() *SortOption {
	if r.Sort == "" {
		return &SortOption{
			Field:     SortFieldName,
			Direction: SortDirectionAsc,
		}
	}

	field, direction := parseSortString(r.Sort)
	if field == "" {
		return &SortOption{
			Field:     SortFieldName,
			Direction: SortDirectionAsc,
		}
	}

	return &SortOption{
		Field:     SortField(field),
		Direction: SortDirection(direction),
	}
}

func (r *TrainingListRequest) GetSearch() string {
	return r.Search
}

func parseSortString(sortStr string) (string, string) {
	if len(sortStr) < 3 {
		return "", ""
	}

	// Split by the last dot to handle fields that might contain dots
	for i := len(sortStr) - 1; i >= 0; i-- {
		if sortStr[i] == '.' {
			field := sortStr[:i]
			direction := sortStr[i+1:]

			// Validate field
			switch field {
			case "name", "level", "created_at":
				// Validate direction
				if direction == "asc" || direction == "desc" {
					return field, direction
				}
			}
			break
		}
	}

	return "", ""
}

func (r *TrainingListRequest) GetOffset() int {
	return (r.GetPage() - 1) * r.GetLimit()
}

// Validate validates the request parameters
func (r *TrainingListRequest) Validate() map[string]string {
	errors := make(map[string]string)

	if r.Page < 1 {
		errors["page"] = "page must be greater than 0"
	}

	if r.Limit < 1 {
		errors["limit"] = "limit must be greater than 0"
	} else if r.Limit > 100 {
		errors["limit"] = "limit must not exceed 100"
	}

	if r.Sort != "" {
		field, direction := parseSortString(r.Sort)
		if field == "" || direction == "" {
			errors["sort"] = "invalid sort format. Use format: field.direction (e.g., name.desc)"
		} else {
			validFields := map[string]bool{
				"name":       true,
				"level":      true,
				"created_at": true,
			}
			if !validFields[field] {
				errors["sort"] = "invalid sort field. Allowed fields: name, level, created_at"
			}
			if direction != "asc" && direction != "desc" {
				errors["sort"] = "invalid sort direction. Use: asc or desc"
			}
		}
	}

	return errors
}

// NewTrainingListRequestFromQuery creates a request from query parameters
func NewTrainingListRequestFromQuery(queries map[string]string) *TrainingListRequest {
	req := &TrainingListRequest{
		Page:   1,
		Limit:  10,
		Sort:   "name.asc",
		Search: "",
	}

	if pageStr, exists := queries["page"]; exists {
		if page, err := strconv.Atoi(pageStr); err == nil {
			req.Page = page
		}
	}

	if limitStr, exists := queries["limit"]; exists {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			req.Limit = limit
		}
	}

	if sort, exists := queries["sort"]; exists {
		req.Sort = sort
	}

	if search, exists := queries["search"]; exists {
		req.Search = search
	}

	return req
}
