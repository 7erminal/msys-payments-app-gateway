package requests

type PaymentApiRequestDTO struct {
	InitiatedBy     int64
	Amount          float32
	Service         int64
	Sender          string
	Reciever        string
	PaymentMethod   int64
	TransactionId   int64
	PaymentProofUrl string
	ReferenceNumber string
	CallThirdParty  bool
}

type RequestMoneyApiRequestDTO struct {
	InitiatedBy         string
	Amount              float64
	Service             string
	Sender              string
	Reciever            string
	PhoneNumber         string
	CustomerName        string
	CustomerMsisdn      string
	CustomerEmail       string
	SenderAccount       string
	ReceiverAccount     string
	Currency            string
	PaymentMethod       string
	TransactionId       string
	PaymentProofUrl     string
	ReferenceNumber     string
	CallThirdParty      bool
	Operator            string
	Network             string
	ServiceNetwork      string
	ServicePackage      string
	ClientId            string
	CallbackServiceCode string
}

type MakePaymentApiRequestDTO struct {
	InitiatedBy         string
	Amount              float64
	Service             string
	ServiceCode         string
	Sender              string
	Reciever            string
	SenderAccount       string
	ReceiverAccount     string
	Currency            string
	PaymentMethod       string
	TransactionId       string
	PaymentProofUrl     string
	ReferenceNumber     string
	CallThirdParty      bool
	Operator            string
	Network             string
	ServiceNetwork      string
	ServicePackage      string
	ClientId            string
	CallbackServiceCode string
}

type PaymentRequestApiRequestDTO struct {
	Amount              float64
	Service             string
	PaymentMethod       string
	SenderAccount       string
	ReceiverAccount     string
	ClientId            string
	Network             string
	ServiceNetwork      string
	ServicePackage      string
	MobileNumber        string
	TransactionId       string
	CallbackServiceCode string
}

type MomoPaymentRequestDTO struct {
	PaymentId          string
	CustomerName       string
	CustomerMsisdn     string
	CustomerEmail      string
	Operator           string
	Amount             float64
	PrimaryCallbackUrl string
	Description        string
	ClientReference    string
}

type MomoPaymentApiRequestDTO struct {
	PaymentId          string
	CustomerName       string
	CustomerMsisdn     string
	CustomerEmail      string
	Operator           string
	Amount             float64
	PrimaryCallbackUrl string
	Description        string
	ClientReference    string
	Channel            string
	ClientId           string
}

type DepositAPIRequest struct {
	Amount      float64 `json:"amount" valid:"required~Amount is required"`
	Destination string  `json:"destination" valid:"required~Destination is required"`
	Source      string  `json:"source" valid:"required~Source is required"`
	ClientId    string  `json:"client_id" valid:"required~Client ID is required"`
	CreatedBy   string  `json:"created_by" valid:"required~Created By is required"`
	DepositType string  `json:"deposit_type" valid:"required~Deposit Type is required"`
}

type AgentDepositRequest struct {
	CustomerName   string  `json:"customerName"`
	CustomerNumber string  `json:"customerNumber"`
	Amount         float64 `json:"amount" valid:"required~Amount is required"`
	Destination    string  `json:"destination" valid:"required~Destination is required"`
	Source         string  `json:"source" valid:"required~Source is required"`
	PaymentMethod  string  `json:"payment_method" valid:"required~Payment method is required"`
	ClientId       string  `json:"client_id" valid:"required~Client ID is required"`
}

type WithdrawalAPIRequest struct {
	Amount      float64 `json:"amount" valid:"required~Amount is required"`
	Destination string  `json:"destination" valid:"required~Destination is required"`
	Source      string  `json:"source" valid:"required~Source is required"`
	ClientId    string  `json:"client_id" valid:"required~Client ID is required"`
}
