package request

type SubscribeRequest struct {
	Email      string `json:"email" validate:"required,email"`
	FirstName  string `json:"firstName" validate:"omitempty,max=120"`
	LastName   string `json:"lastName" validate:"omitempty,max=120"`
	Phone      string `json:"phone" validate:"omitempty,max=64"`
	Company    string `json:"company" validate:"omitempty,max=160"`
	DatabaseID string `json:"databaseId" validate:"omitempty,max=128"`
	Category   string `json:"category" validate:"omitempty,max=32"`
	Notes      string `json:"notes" validate:"omitempty,max=2000"`
}

type UnsubscribeRequest struct {
	Email string `json:"email" validate:"required,email"`
}
