package utils

type GetFolderResult struct {
	Folders []*FolderMeta `json:"FOLDER"`
}

type FolderMeta struct {
	FolderName string `json:"FOLDERNAME"`
	FolderID   string `json:"FOLDERID"`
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
	Response *CreateFolderResponseData `json:"response"`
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
	DataSets []DataSet `json:"response"`
}

type DataSet map[string]interface{}
