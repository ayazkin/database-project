package productassemblylabor

type ProductAssemblyLabor struct {
	ProductCode     string  `json:"product_code"`
	PartCode        string  `json:"part_code"`
	PartName        string  `json:"part_name"`
	PartType        string  `json:"part_type"`
	OperationNum    int64   `json:"operation_num"`
	QuantityPerOper int64   `json:"quantity_per_oper"`
	JobCode         int64   `json:"job_code"`
	WorkerGrade     int64   `json:"worker_grade"`
	TarrifCode      int64   `json:"tarrif_code"`
	PrepTimeInMin   float64 `json:"prep_time_in_min"`
	PieceTimeInMin  float64 `json:"piece_time_in_min"`
}
