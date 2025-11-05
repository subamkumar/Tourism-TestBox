package main

import (
	"time"
)

type BlogData struct {
	Id                  string
	Title               string
	SeoTitleSameAsTitle bool
	SeoTitle            string
	CreatorId           string
	ThumbnailImage      string
	CreatorType         string
	Verified            bool
	SeoScan             bool
	CustomURL           string
	SeoDescription      string
	DateOfCreation      time.Time
	Published           bool
	LastUpdatedTime     time.Time
	Content             string
	Active              bool
	AdminDeactivation   bool
	What                []ForWhat
	Views               int64
	Likes               []ForWhat
	LikesCount          int64
	Blocked             bool
	BlockedReason       string
}

type Likes struct {
	UserId string
	Like   bool // true for thumbs up and false for thumbs down
}

type ForWhat struct {
	For   string
	ForId string
}
