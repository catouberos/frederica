package models

type Birthday struct {
	ArtistID int64  `json:"id"`
	Name     string `json:"name"`
	Date     Date   `json:"birth"`
	Month    uint   `json:"month"`
	Day      uint   `json:"day"`
	Sex      int    `json:"sex"`
}
