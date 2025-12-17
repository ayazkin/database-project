package handlers

type laborcostCreateRequest struct {
	ProductCode    string `json:"product_code"`
	OperationNum   int64  `json:"operation_num"`
	JobCode        int64  `json:"job_code"`
	WorkerGrade    int64  `json:"worker_grade"`
	TarrifCode     int64  `json:"tarrif_code"`
	PrepTimeInMin  int64  `json:"prep_time_in_mins"`
	PieceTimeInMin int64  `json:"piece_time_in_mins"`
}

type laborcostUpdateRequest struct {
	JobCode        int64 `json:"job_code"`
	WorkerGrade    int64 `json:"worker_grade"`
	TarrifCode     int64 `json:"tarrif_code"`
	PrepTimeInMin  int64 `json:"prep_time_in_mins"`
	PieceTimeInMin int64 `json:"piece_time_in_mins"`
}
