package dto

// 批量操作的动作名。与服务层已有的单条接口一一对应，前端只需传动作名与 id 列表，
// 不必自己拼 n 个请求。
const (
	BatchActionPublish   = "publish"
	BatchActionUnpublish = "unpublish"
	BatchActionFeature   = "feature"
	BatchActionUnfeature = "unfeature"
	BatchActionPin       = "pin"
	BatchActionUnpin     = "unpin"
	BatchActionDelete    = "delete"
)

// BatchMaxIDs 是单次批量操作允许的最大 id 数。
//
// 有上限不是性能考虑，而是失败语义的考虑：批量接口是逐条执行的，条数越多
// "部分成功"越可能出现，调用方需要展示的失败明细也越长。100 条已经远超后台
// 手工勾选的现实规模。
const BatchMaxIDs = 100

// AdminBatchRequest 批量操作请求。
//
// Action 必须是上面七个常量之一；IDs 去重后按顺序处理，空列表视为参数错误。
type AdminBatchRequest struct {
	Action string   `json:"action" binding:"required,oneof=publish unpublish feature unfeature pin unpin delete"`
	IDs    []string `json:"ids" binding:"required,min=1,dive,required"`
}

// AdminBatchItemResult 单条记录的执行结果。
type AdminBatchItemResult struct {
	ID    string `json:"id"`
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

// AdminBatchResult 批量操作的汇总结果。
//
// 本接口**不追求原子性**：逐条执行、单条失败不影响其余条目。因此必须同时给出
// 汇总计数与逐条结果——只回一个 200 会让前端以为全部成功，而只回失败列表又
// 无法区分"没执行"和"执行成功"。
type AdminBatchResult struct {
	Action    string                `json:"action"`
	Total     int                   `json:"total"`
	Succeeded int                   `json:"succeeded"`
	Failed    int                   `json:"failed"`
	Results   []AdminBatchItemResult `json:"results"`
}
