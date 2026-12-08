package lbp_xml

import (
	"database/sql"
	"encoding/xml"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/common"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/npdata"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
	"github.com/google/uuid"
)

type User struct {
	XMLName    xml.Name        `db:"-"`
	ID         uuid.UUID       `xml:"-" db:"id"`
	PSN_UID    string          `xml:"-" db:"psn_uid"`
	RPCN_UID   string          `xml:"-" db:"rpcn_uid"`
	Type       string          `xml:"type,attr" db:"-"`
	NpHandle   npdata.NpHandle `xml:"npHandle" db:"-"`
	Username   string          `xml:"-" db:"username"`
	AvatarHash sql.NullString  `xml:"-" db:"avatar_hash"`
	Biography  string          `xml:"biography" db:"bio"`

	Planets  string `xml:"planets" db:"planets"` // The resource of the planet for the game asking, picked by the query
	CCPlanet string `xml:"-" db:"planet_cc"`

	Game                      string          `xml:"game"`
	Lbp1UsedSlots             int             `xml:"lbp1UsedSlots"`
	EntitledSlots             int             `xml:"entitledSlots" db:"entitled_slots"`
	FreeSlots                 int             `xml:"freeSlots" db:"free_slots"`
	CrossControlUsedSlots     int             `xml:"crossControlUsedSlots"`
	CrossControlEntitledSlots int             `xml:"crossControlEntitledSlots"`
	CrossControlFreeSlots     int             `xml:"crossControlFreeSlots"`
	Lbp2UsedSlots             int             `xml:"lbp2UsedSlots" db:"used_slots"`
	Lbp2EntitledSlots         int             `xml:"lbp2EntitledSlots"`
	Lbp2FreeSlots             int             `xml:"lbp2FreeSlots"`
	Lbp3UsedSlots             int             `xml:"lbp3UsedSlots"`
	Lbp3EntitledSlots         int             `xml:"lbp3EntitledSlots"`
	Lbp3FreeSlots             int             `xml:"lbp3FreeSlots"`
	Lists                     int             `xml:"lists"`
	ListsQuota                int             `xml:"lists_quota"`
	HeartCount                int             `xml:"heartCount" db:"heart_count"`
	ReviewCount               int             `xml:"reviewCount" db:"review_count"`
	CommentCount              int             `xml:"commentCount" db:"comment_count"`
	PhotosByMeCount           int             `xml:"photosByMeCount" db:"photos_by_me_count"`
	PhotosWithMeCount         int             `xml:"photosWithMeCount" db:"photos_with_me_count"`
	CommentsEnabled           bool            `xml:"commentsEnabled" db:"comments_enabled"`
	Location                  common.Location `xml:"location"`
	LocationX                 int32           `xml:"-" db:"location_x"`
	LocationY                 int32           `xml:"-" db:"location_y"`
	FavouriteSlotCount        int             `xml:"favouriteSlotCount" db:"favourite_slot_count"` // the game reads these three in camelCase
	FavouriteUserCount        int             `xml:"favouriteUserCount" db:"favourite_user_count"`
	QueuedLevelCount          int             `xml:"lolcatftwCount" db:"queued_slot_count"`
	Pins                      string          `xml:"pins" db:"pins"` // the profile pins, comma separated
	StaffChallengeGoldCount   string          `xml:"staffchallengegoldcount"`
	StaffChallengeSilverCount string          `xml:"staffchallengesilvercount"`
	StaffChallengeBronzeCount string          `xml:"staffchallengebronzecount"`
	ClientsConnected          struct {
		LittleBigPlanet     bool `xml:"lbp1"`
		LittleBigPlanet2    bool `xml:"lbp2"`
		LittleBigPlanet3PS4 bool `xml:"lbp3ps4"`
		LittleBigPlanet3PS3 bool `xml:"lbp3ps3"`
	} `xml:"clientsConnected"`

	BooHash string `xml:"boo2,omitempty" db:"boo_icon"`
	MehHash string `xml:"meh2,omitempty" db:"meh_icon"`
	YayHash string `xml:"yay2,omitempty" db:"yay_icon"`

	LevelVisibility   sql.NullString `xml:"-" db:"level_visibility"`
	ProfileVisibility sql.NullString `xml:"-" db:"profile_visibility"`
}

// PlanetUpdate is the planets in an updateUser body, whose root is <user> or <updateUser>
type PlanetUpdate struct {
	XMLName  xml.Name
	Planets  string `xml:"planets,omitempty"`            // The resource of the planet for the current game
	CCPlanet string `xml:"crossControlPlanet,omitempty"` // The planet for cross controller
}
type UpdateUser struct {
	XMLName   xml.Name
	Biography string                         `xml:"biography" db:"bio"`
	Icon      string                         `xml:"icon,omitempty"` // The resource of the users icon
	Location  *common.Location               `xml:"location,omitempty"`
	Slots     slot.List[slot.UpdateUserSlot] `xml:"slots,omitempty"`
	BooHash   string                         `xml:"boo2,omitempty"`
	MehHash   string                         `xml:"meh2,omitempty"`
	YayHash   string                         `xml:"yay2,omitempty"`
}
