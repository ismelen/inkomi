package dtos

type KoboLinkResponse struct {
	Code string `json:"code"`
	URL  string `json:"url"`
}

func NewKoboLinkResponse(baseURL, code string) *KoboLinkResponse {
	return &KoboLinkResponse{Code: code, URL: baseURL + "/k/" + code}
}
