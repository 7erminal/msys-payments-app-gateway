package requests

type LoginApiRequest struct {
	PhoneNumber  string
	Password     string
	SourceSystem string
	ClientId     string
}

type LoginUserApiRequest struct {
	Username     string
	Password     string
	SourceSystem string
	ClientId     string
}

type CustomerPinValidationApiRequest struct {
	Username     string
	Pin          string
	SourceSystem string
	ClientId     string
}

type CustomerPinValidationRequest struct {
	Pin      string
	ClientId string
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"token"`
}

type RefreshTokenApiRequest struct {
	RefreshToken string
	Username     string
	ClientId     string
}

type LoginRequest struct {
	PhoneNumber string
	Password    string
	ClientId    string `validate:"omitempty"`
}

type UserLoginRequest struct {
	Username string
	Password string
	ClientId string `validate:"omitempty"`
}

type RegisterUserRequest struct {
	RequestId    string
	ClientId     int64  `validate:"required"`
	Name         string `validate:"required"`
	Email        string
	Gender       string `validate:"required"`
	MobileNumber string `validate:"required"`
	Password     string `validate:"required"`
	Dob          string `validate:"required"`
	Username     string `validate:"required"`
	Role         string `validate:"required"`
}

type RegisterUserApiRequest struct {
	Username     string
	Name         string
	Password     string `orm:"size(255)"`
	Email        string `orm:"size(255)"`
	Gender       string `orm:"size(255)"`
	Dob          string `orm:"size(255)"`
	PhoneNumber  string `orm:"size(255)"`
	Role         string `orm:"size(255)"`
	Branch       *string
	RoleRequired bool
}

type RegisterRequest struct {
	FirstName    string `validate:"required"`
	LastName     string `validate:"required"`
	Email        string
	Gender       string `validate:"required"`
	MobileNumber string `validate:"required"`
	Password     string `validate:"required"`
	Dob          string `validate:"required"`
	Username     string `validate:"required"`
	IsPin        bool   `default:"false"`
}

type RegisterApiRequest struct {
	FirstName    string
	LastName     string
	Gender       string
	MobileNumber string
	ClientId     string
	Password     string
	Dob          string
	Username     string
}

type OpenAccountRequest struct {
	ClientId int64 `validate:"required"`
}

type ResetPassword struct {
	Username    string `validate:"required"`
	NewPassword string `validate:"required"`
	// ClientId    string `validate:"required"`
}

type ChangePasswordRequest struct {
	OldPassword string `validate:"required"`
	NewPassword string `validate:"required"`
}

type OpenAccountApiRequest struct {
	FirstName            string
	LastName             string
	Gender               string
	MobileNumber         string
	ChargeAmount         string
	ClientId             string
	Source               string
	TransactionReference string
}

type AddCustomerAccountApiRequest struct {
	AccountNumber string `json:"account_number" validate:"required"`
	AccountAlias  string `json:"account_alias" validate:"required"`
	CreatedBy     int    `json:"created_by" validate:"required"`
	Active        int    `json:"active" validate:"required,oneof=0 1"`
}

type VerifyCustomerApiRequest struct {
	Username     string
	FirstName    string
	LastName     string
	Email        string
	Dob          string
	Gender       string
	MobileNumber string
	ClientId     string
}

type ActivateVerifiedCustomerRequest struct {
	MobileNumber string
	Username     string
}

type ActivateVerifiedCustomerApiRequest struct {
	MobileNumber string
	Username     string
	ClientId     string
}

type AccountIdApiRequest struct {
	AccountId string
	ClientId  string
}

type NumberExistsApiRequest struct {
	MobileNumber string
	ClientId     string
}

type NameInquiryApiRequestDTO struct {
	CustomerMsisdn string
	Channel        string
}

type AccountBalanceApiRequest struct {
	AccountNumber string
	ClientId      string
}

type UpdateAccountBalanceApiRequest struct {
	AccountId     int64
	AccountNumber string
	Balance       float64
	ModifiedBy    int
	Reason        string
	ClientId      string
}

type ClientApiRequest struct {
	ClientId string
}

type MobileNumberRequest struct {
	MobileNumber string
}

type UsernameRequest struct {
	Username string
}

type AddCustomer struct {
	Email        string
	Name         string
	PhoneNumber  string
	Location     string
	IdType       string
	IdNumber     string
	ImagePath    string
	AddedBy      string
	CustomerType string
	Branch       string
	Dob          string
	Status       string
	SourceSystem string
}

type ResetPinRequest struct {
	Number      string
	OldPassword string
	NewPassword string
	ClientId    string
}

type ResetPinApiRequest struct {
	Number      string
	OldPassword string
	NewPassword string
	ClientId    string
}

type ResetCustomerPinRequest struct {
	Password string
	Pin      string
}

type UpdateCustomerPinRequest struct {
	Password string
	Pin      string
}

type ChangeCustomerPinRequest struct {
	Password string
	OldPin   string
	NewPin   string
}

type ChangeCustomerPinApiRequest struct {
	Username   string
	OldPin     string
	NewPin     string
	ClientCode string
}

type ResetCustomerPinApiRequest struct {
	Username   string
	Password   string
	Pin        string
	ClientCode string
}

type UpdateCustomerPinApiRequest struct {
	Username   string
	Pin        string
	ClientCode string
}

type SignIn struct {
	Email    string
	Password string
}

type ChangePassword struct {
	OldPassword string
	NewPassword string
}

type EmailReq struct {
	Email string
}

type EmailTokenReq struct {
	Email    string
	Password string
	Token    string
}

type EmailPasswordReq struct {
	Email    string
	Password string
}

type UpdateCustomer struct {
	Email       string
	Name        string
	PhoneNumber string
	Location    string
	IdType      string
	IdNumber    string
	ImagePath   string
	Branch      int64
	UserId      int64
	CustomerId  int64
	Status      int
}

type AddCustomerEmergencyContact struct {
	Name        string
	PhoneNumber string
}

type AddCustomerGuarantor struct {
	Name        string
	PhoneNumber string
}

type EditCustomerEmergencyContact struct {
	CustomerEmergencyContactId int64
	Name                       string
	PhoneNumber                string
}

type EditCustomerGuarantor struct {
	CustomerGuarantorId int64
	Name                string
	PhoneNumber         string
}

type Registration struct {
	Email       string
	FirstName   string
	LastName    string
	ImagePath   string
	PhoneNumber string
	Password    string
	Token       string
}

type RegisterUser struct {
	Email       string
	Name        string
	Gender      string
	PhoneNumber string
	Password    string
	Dob         string
	RoleId      string
	Branch      string
}

type UpdateUser struct {
	Email         string
	Name          string
	PhoneNumber   string
	Location      string
	Gender        string
	MaritalStatus string
	ImagePath     string
	Branch        int64
	UserId        int64
	Status        int
	Address       string
}

type AddCustomerCredential struct {
	CustomerId int64
	Username   string
	Password   string
	Pin        string
}

type CreateCustomerAccountApiRequest struct {
	AccountNumber string
	AccountAlias  string
	AccountType   string
	Reference     string
	Balance       float64
	CreatedBy     int
	Active        int
	CustomerId    int64
}

type CustomerAccountAnomaliesRequest struct {
	AccountNumber  string
	Amount         float64
	Desc           string
	Balance        float64
	CheckedBalance float64
	CreatedBy      int
	ModifiedBy     int
	Active         int
	AutoCorrect    bool
}

type AccountNumberRequest struct {
	AccountNumber string
	ClientId      string
}

type DeleteUserRequest struct {
	Username string
	ClientId string
}

type DeleteUserApiRequest struct {
	Username string
	ClientId string
}
