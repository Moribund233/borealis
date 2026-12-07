package service

import (
	"errors"
	"fmt"

	"github.com/molder/borealis/internal/dto"
	"gorm.io/gorm"
)

// errBatchTargetMissing 表示批量操作里某条 id 在库中不存在。
//
// 单条接口的语义是"影响 0 行也算成功"（`UpdateStatus` 等的既定行为，调用方
// 不需要区分），这个约定在单条场景下没问题。但批量场景不能沿用：
// 用户勾了 3 条、其中一条已被别人删掉，若把它算作成功，就会看到"3 条全部
// 成功"而实际上少改了一条。因此批量路径在调用单条方法前先确认存在性。
var errBatchTargetMissing = errors.New("not found")

// runBatch 按顺序逐条执行一个批量动作，汇总成带明细的结果。
//
// 抽成泛型辅助是因为文章与项目的批量接口除了"每条该调哪个方法"之外完全相同：
// 都是逐条执行、单条失败不影响其余、最后给出汇总。把循环与计数写两遍，
// 迟早会出现一边统计口径和另一边不一致。
//
// ids 会先去重并保持首次出现的顺序：同一篇被勾两次不该执行两次，否则
// "设为精选"这类幂等动作看不出问题，"删除"会在第二次报噪音错误。
//
// exists 用于在动手前确认目标是否存在。传 nil 表示跳过这项检查（给确实不关心
// 存在性的动作留口子），但文章与项目的批量都会传。
func runBatch(action string, ids []string, exists func(id string) (bool, error), apply func(id string) error) *dto.AdminBatchResult {
	unique := dedupeStrings(ids)
	result := &dto.AdminBatchResult{
		Action:  action,
		Total:   len(unique),
		Results: make([]dto.AdminBatchItemResult, 0, len(unique)),
	}

	for _, id := range unique {
		item := dto.AdminBatchItemResult{ID: id, OK: true}

		if err := checkBatchTarget(exists, id); err != nil {
			item.OK = false
			item.Error = err.Error()
			result.Failed++
			result.Results = append(result.Results, item)
			continue
		}

		if err := apply(id); err != nil {
			item.OK = false
			item.Error = err.Error()
			result.Failed++
		} else {
			result.Succeeded++
		}
		result.Results = append(result.Results, item)
	}

	return result
}

// checkBatchTarget 确认目标存在；exists 为 nil 时直接放行。
//
// 查库本身出错时**不**当成"不存在"：那是服务端故障，文案如实透出，
// 否则一次数据库抖动会被误报成"这些文章都不见了"。
func checkBatchTarget(exists func(id string) (bool, error), id string) error {
	if exists == nil {
		return nil
	}
	found, err := exists(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errBatchTargetMissing
		}
		return err
	}
	if !found {
		return errBatchTargetMissing
	}
	return nil
}

// dedupeStrings 去重并保留首次出现的顺序。
//
// 空串不参与去重判断以外的处理：调用方由 binding 的 dive,required 挡住空 id，
// 这里只负责把重复项收掉。
func dedupeStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

// unknownBatchAction 生成动作名非法时的业务错误。
//
// handler 层已经用 binding 的 oneof 挡过一次，这里是第二道：service 也可能被
// 别的入口（比如以后的 CLI 或导入脚本）调用，不该假设调用方一定校验过。
func unknownBatchAction(action string) error {
	return fmt.Errorf("unknown batch action: %s", action)
}
