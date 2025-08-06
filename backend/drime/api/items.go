// Package api has type definitions for drime

package api

// FileTypes
const (
	FileTypeImage  = "image"
	FileTypeFolder = "folder"
	FileTypeText   = "text"
	FileTypeAudio  = "audio"
	FileTypeVideo  = "video"
	FileTypePdf    = "pdf"
)

// FileEntry describes a folder or a file as returned by Get Folder Items and others
type FileEntry struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	FileName    string     `json:"file_name"`
	FileSize    int64      `json:"file_size"`
	ParentID    int64      `json:"parent_id"`
	Thumbnail   string     `json:"thumbnail"`
	Mime        string     `json:"mime"`
	URL         string     `json:"url"`
	Hash        string     `json:"hash"`
	Type        string     `json:"type"`
	Description string     `json:"description"`
	DeletedAt   string     `json:"deleted_at"`
	CreatedAt   string     `json:"created_at"`
	UpdatedAt   string     `json:"Updated_at"`
	Path        string     `json:"path"`
	Users       []UserMini `json:"users"`
}

type UserMini struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

type User struct {
	ID          int64  `json:"id"`
	AccessToken string `json:"access_token"`
	DisplayName string `json:"display_name"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"Updated_at"`
}

type Tag struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Folders struct {
	Name     string `json:"name"`
	ParentID int64  `json:"parentId"`
}

type FolderCreated struct {
	Status string    `json:"status"`
	Folder FileEntry `json:"folder"`
}
