// platoform/models/models.go
package models

//"database/sql"  //not using any sql

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type PostGres struct {
	Host      string
	Port      int
	User      string
	Password  string
	DbName    string
	SSLMode   string
	Connected bool
}

type DataSet struct {
	LocalId         string `db:"local_id"`
	FirstName       string `db:"first_name"`
	MiddleName      string `db:"middle_name"`
	LastName        string `db:"last_name"`
	CellPhoneNumber string `db:"cell_phone_number"`
	Email           string `db:"email"`
	Dob             string `db:"dob"`
}
type Venue struct {
	Rec_num    uint64          `json:"rec_num"`
	Venue_id   sql.NullString  `json:"venue_id"`
	Name       sql.NullString  `json:"name"`
	Address    sql.NullString  `json:"address"`
	Is_outdoor bool            `json:"is_outdoor"`
	Phone      sql.NullString  `json:"phone"`
	Created_at sql.NullString  `json:"created_at"`
	Updated_at sql.NullString  `json:"updated_at"`
	Longitude  float32         `json:"longitude"`
	Latitude   float32         `json:"latitude"`
	Free       sql.NullBool    `json:"free"`
	CityState  sql.NullString  `json:"city_state"`
	Verified   sql.NullBool    `json:"verified"`
	Activities []VenueActivity `json:"activities"`
	Reviews    []VenueReview   `json:"reviews"`
}

type VenueActivity_db struct {
	Venue_act_id  sql.NullInt16  `json:"venue_act_id"`
	Venue_id      sql.NullString `json:"venue_id"`
	Act_id        sql.NullInt16  `json:"act_id"`
	Accomodations sql.NullString `json:"accomodations"`
	Quality       sql.NullInt16  `json:"quality"`
	Cost          sql.NullString `json:"cost"`
	Image1        sql.NullString `json:"image1"`
	Image2        sql.NullString `json:"image2"`
	Image3        sql.NullString `json:"image3"`
	Description   sql.NullString `json:"description"`
}

type VenueActivity struct { // sent to clients (no venue_id)
	Venue_act_id  int            `json:"venue_act_id"`
	Act_id        sql.NullInt16  `json:"act_id"`
	Accomodations sql.NullString `json:"accomodations"`
	Quality       sql.NullInt16  `json:"quality"`
	Cost          sql.NullString `json:"cost"`
	Image1        sql.NullString `json:"image1"`
	Image2        sql.NullString `json:"image2"`
	Image3        sql.NullString `json:"image3"`
	Description   sql.NullString `json:"description"`
}

// Moderation queue -------------------------------------------------------

type VenueRequest struct {
	RequestID     uuid.UUID      `json:"request_id" db:"request_id"`
	UserID        uuid.UUID      `json:"user_id"   db:"user_id"`
	Name          string         `json:"name"      db:"name"`
	ActID         int16          `json:"act_id"    db:"act_id"`
	Address       string         `json:"address"   db:"address"`
	Longitude     float64        `json:"longitude" db:"longitude"`
	Latitude      float64        `json:"latitude"  db:"latitude"`
	IsOutdoor     bool           `json:"is_outdoor" db:"is_outdoor"`
	Free          bool           `json:"free"       db:"free"`
	Phone         sql.NullString `json:"phone"      db:"phone"`
	Description   sql.NullString `json:"description" db:"description"`
	Accomodations sql.NullString `json:"accomodations" db:"accomodations"`
	Quality       sql.NullInt16  `json:"quality" db:"quality"`
	Cost          sql.NullString `json:"cost" db:"cost"`
	Images        []string       `json:"images" db:"images"` // JSONB
	Status        string         `json:"status" db:"status"`
	CreatedAt     time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at" db:"updated_at"`
}

type GameIcon struct {
	Icon_name   string  `json:"icon_name"`
	Skill_level int16   `json:"skill_level"`
	Longitude   float32 `json:"longitude"`
	Latitude    float32 `json:"latitude"`
	City_state  string  `json:"city_state"` // JUST ADDED -- from venues table in db
}

type VenueReview struct {
	Review_id    int            `json:"review_id" db:"review_id"`
	Venue_act_id int            `json:"venue_act_id" db:"venue_act_id"`
	User_id      uuid.UUID      `json:"user_id" db:"user_id"`
	Rating       int            `json:"rating" db:"rating"`
	Content      string         `json:"content" db:"content"`
	Created_at   time.Time      `json:"created_at" db:"created_at"`
	Updated_at   time.Time      `json:"updated_at" db:"updated_at"`
	Image        sql.NullString `json:"image" db:"image"`
	// Joined fields
	FirstName sql.NullString `json:"first_name,omitempty" db:"first_name"`
	LastName  sql.NullString `json:"last_name,omitempty" db:"last_name"`
	Avatar    sql.NullString `json:"avatar,omitempty" db:"avatar"`
}

type Game_db struct {
	Game_id       sql.NullString `json:"game_id"`
	Venue_act_id  sql.NullInt16  `json:"venue_act_id"`
	Min_players   sql.NullInt16  `json:"min_players"`
	Max_players   sql.NullInt16  `json:"max_players"`
	Skill_level   sql.NullInt16  `json:"skill_level"`
	Created_at    sql.NullTime   `json:"created_at"` // Use sql.NullTime for TIMESTAMP columns
	Updated_at    sql.NullTime   `json:"updated_at"` // Use sql.NullTime for TIMESTAMP columns
	Time          sql.NullTime   `json:"time"`
	Cost          sql.NullString `json:"cost"`
	Cost_Option   sql.NullInt16  `json:"cost_option"`
	Event_Details sql.NullString `json:"event_details"`
	Host_id       sql.NullString `json:"host_id"`
	Charged       sql.NullBool   `json:"charged"`
}

type Activity struct {
	Act_id              string `json:"act_id"`
	Name                string `json:"name"`
	Live                bool   `json:"live"`
	Default_min_players int16  `json:"default_min_players"`
	Default_max_players int16  `json:"default_max_players"`
	Icon_name           string `json:"icon_name"`
}

type Achievement struct {
	Ach_id      int    `json:"ach_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon_name   string `json:"icon_name"`
	Goal        int    `json:"goal"`
	Live        bool   `json:"live"`
	Title       string `json:"title"`
}

type UserAchievement struct {
	User_id string `json:"user_id"`
	Ach_id  int    `json:"ach_id"`
	Curr    int    `json:"curr"`
}

type VenueActivityWithIcon struct {
	VenueActID int16         `json:"venue_act_id"`
	Venue_id   string        `json:"venue_id"`
	Name       string        `json:"name"`
	Address    string        `json:"address"`
	Phone      string        `json:"phone"`
	Longitude  float64       `json:"longitude"`
	Latitude   float64       `json:"latitude"`
	Icon_name  string        `json:"icon_name"`
	Image1     string        `json:"image1"`
	Image2     string        `json:"image2"`
	Image3     string        `json:"image3"`
	Quality    int16         `json:"quality"`
	Is_outdoor bool          `json:"is_outdoor"`
	Free       bool          `json:"free"`
	Cost       string        `json:"cost"`
	Verified   bool          `json:"verified"`
	Reviews    []VenueReview `json:"reviews"`
}

// models/models.go

type UserGame struct {
	User_id string `json:"user_id"`
	Game_id string `json:"game_id"`
}
type UserSkill struct {
	User_id     string `json:"user_id"`
	Act_id      string `json:"act_id"`
	Skill_level int16  `json:"skill_level"`
}

type User struct {
	User_id          string         `json:"user_id"`
	Clerk_id         string         `json:"clerk_id"`
	Avatar           string         `json:"avatar"`
	First_name       string         `json:"first_name"`
	Last_name        string         `json:"last_name"`
	Email            string         `json:"email"`
	Phone_number     string         `json:"phone_number"`
	Dob              string         `json:"dob"`       // store as string in ISO8601 format, e.g., "1990-01-01"
	One_liner        string         `json:"one_liner"` // A short description or tagline
	Title            string         `json:"title"`     // achievement title
	Gender           string         `json:"gender"`    // "male", "female", "other"
	Passkey          sql.NullString `json:"passkey"`   // For passkey auth; you may later hash this
	CreatedAt        sql.NullString `json:"created_at"`
	UpdatedAt        sql.NullString `json:"updated_at"`
	StripeAccountID  sql.NullString `json:"stripe_account_id"`
	StripeCustomerID sql.NullString `json:"stripe_customer_id"`
	Subscribed       bool           `json:"subscribed"`
}

type GroupChat struct {
	GroupChatID string    `db:"groupchat_id" json:"groupchat_id"`
	GameID      string    `db:"game_id"      json:"game_id"`
	CreatedAt   time.Time `db:"created_at"   json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"   json:"updated_at"`
	ChatName    string    `db:"chat_name" json:"chat_name"`
}

type Message struct {
	MessageID   string    `db:"message_id" json:"message_id"`
	GroupChatID string    `db:"groupchat_id" json:"groupchat_id"`
	UserID      string    `db:"user_id" json:"user_id"`
	Text        string    `db:"text" json:"text"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

type Notification struct {
	UserIDs []string               `json:"user_id"`
	Type    string                 `json:"type"`
	Title   string                 `json:"title"`
	Message string                 `json:"message"`
	Data    map[string]interface{} `json:"data,omitempty"`
}

type NotificationDB struct { // for after pulling from db
	NotiID    string                 `json:"noti_id"`
	UserID    string                 `json:"user_id"`
	Type      string                 `json:"type"`
	Title     string                 `json:"title"`
	Message   string                 `json:"message"`
	Data      map[string]interface{} `json:"data,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
	Read      bool                   `json:"read"`
}

type VersionConfig struct {
	IOSMinBuild       int    `json:"ios_min_build"`       // CFBundleVersion
	AndroidMinBuild   int    `json:"android_min_build"`   // versionCode
	MinRuntimeVersion string `json:"min_runtime_version"` // Expo “runtimeVersion”
}
