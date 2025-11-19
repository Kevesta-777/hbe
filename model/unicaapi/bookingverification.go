package unicaapi

type BookingVerificationRequest struct {
	FTPFilePath string `json:"FTPFilePath"`
}

type BookingVerificationResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
