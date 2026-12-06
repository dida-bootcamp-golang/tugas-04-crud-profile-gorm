package dto

type ApiResponse struct {
	Meta ApiResponseMeta `json:"meta" bson:"meta"` // Status text: "OK", "Failed", etc
	Data any             `json:"data" bson:"data"` // response data from function controller, ex : null or {} or [] or "" or true/false or integer
}

type ApiResponseMeta struct {
	Title   string `json:"title" bson:"title"`     // "No Data" | title message client | ex : Success
	Message string `json:"message" bson:"message"` // message for client | ex : success submit data
	Error   error  `json:"error" bson:"error"`
	Time    string `json:"time" bson:"time"`
}

type Pagination struct {
	TotalData   int64   `json:"total_data"  bson:"total_data"`     // total data in database
	Limit       int64   `json:"limit"  bson:"limit"`               // limit
	TotalPage   float64 `json:"total_page"  bson:"total_page"`     // total_rows / limit
	CurrentPage int64   `json:"current_page"  bson:"current_page"` // user sedang buka page berapa
}

type MetaUsecaseResponse struct {
	Title   string `json:"title" bson:"title"`     // "No Data" | title message client | ex : Success
	Message string `json:"message" bson:"message"` // message for client | ex : success submit data
	Error   error  `json:"error" bson:"error"`
}
