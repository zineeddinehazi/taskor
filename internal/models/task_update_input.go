package models

// We use pointers since we check for nil values in the update query.
type UpdateTaskInput struct {
	Title     *string `json:"title"`
	Completed *bool   `json:"completed"`
}
