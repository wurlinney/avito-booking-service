package create_room

type request struct {
	Name        string  `json:"name" example:"Переговорка А"`
	Description *string `json:"description" example:"Большая переговорка на 3 этаже"`
	Capacity    *int    `json:"capacity" example:"10"`
}
