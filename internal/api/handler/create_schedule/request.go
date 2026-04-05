package create_schedule

type request struct {
	DaysOfWeek []int  `json:"daysOfWeek" example:"1,2,3,4,5" swaggertype:"array,integer"`
	StartTime  string `json:"startTime" example:"09:00"`
	EndTime    string `json:"endTime" example:"18:00"`
} // @Description daysOfWeek: 1=Пн, 2=Вт, 3=Ср, 4=Чт, 5=Пт, 6=Сб, 7=Вс. startTime/endTime: формат HH:MM в UTC.
