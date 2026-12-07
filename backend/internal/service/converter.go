package service

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
)

// toTagDTOs 把标签模型转成前端展示用的精简结构。
//
// 只保留展示需要的 label 与 className（颜色/样式类名），丢弃 ID 等内部字段。
// 入参为空时返回空切片而非 nil，便于前端直接遍历。
func toTagDTOs(tags []model.Tag) []dto.Tag {
	result := make([]dto.Tag, 0, len(tags))
	for _, t := range tags {
		result = append(result, dto.Tag{Label: t.Label, ClassName: t.ClassName})
	}
	return result
}

// toProjectDTO 把项目模型转成对外 DTO。
//
// UpdatedAt 是展示文案（"3 天前更新"）而非时间戳，没有更新时间时为空串；
// Links 由数据库里的 JSON 文本解析而来，解析失败会静默退化为空列表，
// 不会让整个项目详情请求失败——项目链接属于附加信息，缺了仍可展示。
func toProjectDTO(project *model.Project) dto.Project {
	updatedAt := ""
	if project.UpdatedAt != nil {
		updatedAt = formatRelativeTime(project.UpdatedAt)
	}

	// 链接字段是历史遗留的 JSON 文本列，内容不可信；解析失败时丢弃而非报错
	links := []dto.ProjectLink{}
	if project.Links != "" {
		_ = json.Unmarshal([]byte(project.Links), &links)
	}

	return dto.Project{
		ID:           project.ID,
		Slug:         project.Slug,
		Name:         project.Name,
		Description:  project.Description,
		Stars:        project.Stars,
		Language:     project.Language,
		LangColor:    project.LangColor,
		Tags:         toTagDTOs(project.Tags),
		Icon:         project.Icon,
		IconGradient: project.IconGradient,
		Featured:     project.Featured,
		UpdatedAt:    updatedAt,
		Links:        links,
	}
}

// formatRelativeTime 把更新时间格式化成中文展示文案。
//
// 分档：一天内按"今天"、一周内按天数、一个月内按周数、更早则退化为绝对日期
// （2006-01-02）。文案由后端拼好，前端不再做本地化；旧版是英文 "Updated 3d ago"，
// 与新设计稿全中文的语气不一致，改版后统一为中文。
// 入参为 nil 时返回空串。未来时间会落入"今天"档。
func formatRelativeTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	d := time.Since(*t)
	switch {
	case d < time.Hour*24:
		return "今天更新"
	case d < time.Hour*24*7:
		return fmt.Sprintf("%d 天前更新", int(d.Hours()/24))
	case d < time.Hour*24*30:
		weeks := int(d.Hours() / 24 / 7)
		return fmt.Sprintf("%d 周前更新", weeks)
	default:
		return fmt.Sprintf("%s 更新", t.Format("2006-01-02"))
	}
}
