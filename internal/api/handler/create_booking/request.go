package create_booking

type request struct {
	SlotID               string `json:"slotId" example:"550e8400-e29b-41d4-a716-446655440000"`
	CreateConferenceLink bool   `json:"createConferenceLink" example:"false"`
} // @Description slotId: UUID слота из списка доступных. createConferenceLink: true - создать ссылку на конференцию.
