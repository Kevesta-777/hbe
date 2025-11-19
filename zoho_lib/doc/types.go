package doc

type AuthResponse struct {
	AuthToken string `json:"access_token"`
	TokenType string `json:"token_type"`
}
type GetFolderResult struct {
	Folders []*FolderMeta `json:"data"`
}

type FolderMeta struct {
	FolderID        string           `json:"id,omitempty"`
	FolderAttribute *FolderAttribute `json:"attributes,omitempty"`
	Type            string           `json:"type,omitempty"`
}

type FolderAttribute struct {
	Type     string `json:"type,omitempty"`
	Name     string `json:"name,omitempty"`
	ParentId string `json:"parent_id,omitempty"`
}

type CreateFolderRequest struct {
	FolderMeta *FolderMeta `json:"data"`
}

/*
{
    "response": {
        "result": {
            "FolderDetails": {
                "FolderDetail": {
                    "folder_name": "test2",
                    "message": "FOLDER_CREATED_SUCCESSFULLY",
                    "folder_id": "br20255e1968944b2460ba05f9f4f29b5ee24"
                }
            }
        },
        "uri": "/files/v1/folders/create"
    }
}
*/
type CreateFolderResponse struct {
	Response *FolderMeta `json:"data"`
}

type CreateFolderResponseData struct {
	ResultData *CreateFolderResponseResult `json:"result"`
}
type CreateFolderResponseResult struct {
	FolderDetails *FolderDetails `json:"FolderDetails"`
}

type FolderDetails struct {
	FolderDetail map[string]string `json:"FolderDetail"`
}

type UploadFileResponse struct {
	FileMetas []*FileMeta `json:"data"`
}

type FileMeta struct {
	FileAttribute *FileAttribute `json:"attributes,omitempty"`
	Type          string         `json:"type,omitempty"`
}

type FileAttribute struct {
	ParentId   string `json:"parent_id,omitempty"`
	FileName   string `json:"FileName,omitempty"`
	ResourceId string `json:"resource_id,omitempty"`
}
