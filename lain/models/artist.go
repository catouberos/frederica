package models

import "time"

type Artist struct {
	Profile   ArtistProfile    `json:"profile"`
	Outline   string           `json:"outline"`
	Casts     []ArtistCast     `json:"cast"`
	Units     []ArtistUnit     `json:"unit"`
	Costars   []ArtistCostar   `json:"costar"`
	Trivia    []ArtistTrivia   `json:"trivia"`
	Video     []ArtistVideo    `json:"video"`
	Twitter   []ArtistTwitter  `json:"twitter"`
	LinkItems []ArtistLinkItem `json:"linkItems"`
}

type ArtistProfile struct {
	ID                int64   `json:"id"`
	CID               int64   `json:"cid"`
	TodofukenID       int     `json:"todofuken_id"`
	Onkun             int64   `json:"onkun"`
	CoID              int     `json:"co_id"`
	FirstName         string  `json:"firstname"`
	LastName          string  `json:"lastname"`
	FullName          string  `json:"name"`
	KatakanaFirstName string  `json:"k_firstname"`
	KatakanaLastName  string  `json:"k_lastname"`
	KatakanaFullName  string  `json:"k_name"`
	RomajiFullName    string  `json:"r_name"`
	OldName           *string `json:"old_name"`
	RealName          string  `json:"real_name"`
	AnotherName       *string `json:"another_name"`
	NickName          string  `json:"nick_name"`
	Sex               int     `json:"sex"`
	Production        int     `json:"production"`
	FanClub           string  `json:"fanclub"`
	Birthday          *Date   `json:"birthday,format:'2006-01-02'"`
	Deathday          *Date   `json:"deathday,format:'2006-01-02'"`
	Height            uint    `json:"height"`
	Weight            uint    `json:"weight"`
	Bust              uint    `json:"bust"`
	Waist             uint    `json:"waist"`
	Hip               uint    `json:"hip"`
	BloodType         string  `json:"bloodtype"`
	Stella            string  `json:"stella"`
	Hobby             string  `json:"hobby"`
	Ability           string  `json:"ability"`
	Favorite          string  `json:"favorite"`
	NotFavorite       string  `json:"notfavorite"`
	Description       string  `json:"description"`
	Age               uint    `json:"age"`
	BirthdayJP        string  `json:"birthday_jp"`
	DeathdayJP        *string `json:"deathday_jp"`
	Company           string  `json:"company"`
	Hometown          string  `json:"hometown"`
}

type ArtistCast struct {
	ID         int64  `json:"id"`
	CategoryID int64  `json:"category_id"`
	RoleID     int64  `json:"role_id"`
	Title      string `json:"title"`
	PlatformID string `json:"platform_id"`
	Role       string `json:"role"`
	SortNo     int    `json:"sort_no"`
}

type ArtistUnit struct {
	ID       int64  `json:"id"`
	UnitName string `json:"unit_name"`
}

type ArtistDisc struct {
	ID          int64      `json:"id"`
	CategoryID  int64      `json:"category_id"`
	CompanyID   int64      `json:"company_id"`
	ItemID      int64      `json:"item_id"`
	Publisher   string     `json:"name"`
	Title       string     `json:"title"`
	ReleaseDate *time.Time `json:"release_date,format:'2006-01-02'"`
	ASINCode    string     `json:"asin_code"`
	Price       int        `json:"price"`
}

type ArtistCostar struct {
	Quantity  int    `json:"quantity"`
	ProfileID int64  `json:"profile_id"`
	Name      string `json:"name"`
	Sex       int    `json:"sex"`
}

type ArtistTrivia struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Name      string `json:"name"`
	Votes     int    `json:"votes"`
	Rating    int    `json:"rating"`
	CreatedAt string `json:"created_on"`
	UID       int64  `json:"uid"`
}

type ArtistVideo struct {
}

type ArtistTwitter struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	ScreenName      string `json:"screen_name"`
	ProfileImageURL string `json:"profile_image_url"`
	ItemID          int64  `json:"item_id"`
	CategoryID      int64  `json:"category_id"`
}

type ArtistLinkItem struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	Category string `json:"category"`
}
