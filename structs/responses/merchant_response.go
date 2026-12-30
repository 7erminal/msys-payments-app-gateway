package responses

import "time"

type Merchant struct {
	MerchantId              string
	MerchantName            string
	MerchantCode            string
	MerchantReferenceNumber string
	Description             string
	Operator                string
	DateCreated             time.Time
	Active                  int
}

type MerchantResponseDTO struct {
	StatusCode    int
	Result        *Merchant
	StatusMessage string
}

type MerchantsResponseDTO struct {
	StatusCode    int
	Result        []*Merchant
	StatusMessage string
}

type MerchantResponse struct {
	Success       bool
	StatusMessage string
	Result        Merchant
}
