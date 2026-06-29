package service

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
)

func toTagDTOs(tags []model.Tag) []dto.Tag {
	result := make([]dto.Tag, 0, len(tags))
	for _, t := range tags {
		result = append(result, dto.Tag{Label: t.Label, ClassName: t.ClassName})
	}
	return result
}

func toProjectDTO(project *model.Project) dto.Project {
	updatedAt := ""
	if project.UpdatedAt != nil {
		updatedAt = formatRelativeTime(project.UpdatedAt)
	}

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

func formatRelativeTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	d := time.Since(*t)
	switch {
	case d < time.Hour*24:
		return "Updated today"
	case d < time.Hour*24*7:
		return fmt.Sprintf("Updated %dd ago", int(d.Hours()/24))
	case d < time.Hour*24*30:
		weeks := int(d.Hours() / 24 / 7)
		return fmt.Sprintf("Updated %dw ago", weeks)
	default:
		return fmt.Sprintf("Updated %s", t.Format("2006-01-02"))
	}
}
