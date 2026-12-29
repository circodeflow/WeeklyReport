package model

type Column struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Required bool     `json:"required"`
	Options  []string `json:"options,omitempty"`
}

// Each publication is immutable. DepartmentID zero means company-wide.
type ReportTemplate struct {
	ID           uint     `json:"id"`
	DepartmentID uint     `json:"department_id" gorm:"index:scope_week"`
	Start        string   `json:"start" gorm:"index:scope_week"`
	Mode         string   `json:"mode"`
	Progress     []Column `json:"progress" gorm:"serializer:json"`
	Plan         []Column `json:"plan" gorm:"serializer:json"`
}

type Tables struct {
	TemplateID uint       `json:"template_id"`
	Progress   [][]string `json:"progress"`
	Plan       [][]string `json:"plan"`
}
