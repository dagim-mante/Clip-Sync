package protocol

type RegisterReq struct {
	Email      string `json:"email" validate:"required,email,max=254"`
	Password   string `json:"password" validate:"required,min=10,max=128"`
	DeviceName string `json:"deviceName" validate:"max=100"`
	Platfrom   string `json:"platform"   validate:"omitempty,oneof=windows macos linux"`
}
