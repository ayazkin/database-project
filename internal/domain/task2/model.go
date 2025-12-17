package task2

type OperationTimeInfo struct {
	ProductCode    string  `json:"product_code"`
	OperationNum   int64   `json:"operation_num"`
	PrepTimeInMin  float64 `json:"prep_time_in_min"`
	PieceTimeInMin float64 `json:"piece_time_in_min"`
	TimeShare      float64 `json:"time_share"`
	MaxPieceTime   float64 `json:"max_piece_time"`
}
