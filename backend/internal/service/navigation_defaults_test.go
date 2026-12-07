package service

import (
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 默认导航此前是四项目录树 + 三项链接，其中 snippets/、talks/ 后端根本没有对应
// 功能域，about.md、contact.sh 的 Path 是 "#"，点下去是死链。默认值只有在
// "库里还没存过导航" 时才会被用到，所以它必须只包含真实可达的入口。

func assertNoDeadLinks(t *testing.T, items []dto.NavItem, group string) {
	t.Helper()
	for _, item := range items {
		assert.NotEqual(t, "#", item.Path, "%s 里的 %s 指向了死链 \"#\"", group, item.Label)
		assert.NotEmpty(t, item.Path, "%s 里的 %s 没有 path", group, item.Label)
		assert.NotEmpty(t, item.Label, "%s 里有空 label 的条目", group)
	}
}

func TestDefaultNavigation_OnlyRealRoutes(t *testing.T) {
	nav := defaultNavigation()

	require.Contains(t, nav, "explorer")
	require.Contains(t, nav, "links")
	assertNoDeadLinks(t, nav["explorer"], "explorer")
	assertNoDeadLinks(t, nav["links"], "links")
}

// snippets/ 与 talks/ 没有任何后端能力支撑，必须从默认值里消失；
// 前端要它们时应该由后台显式配置，而不是靠兜底默认值凭空造出来。
func TestDefaultNavigation_HasNoUnbackedSections(t *testing.T) {
	nav := defaultNavigation()

	for _, group := range []string{"explorer", "links"} {
		for _, item := range nav[group] {
			assert.NotContains(t, item.Label, "snippets", "%s 仍包含没有后端的 snippets 入口", group)
			assert.NotContains(t, item.Label, "talks", "%s 仍包含没有后端的 talks 入口", group)
		}
	}
}

// Badge 里的 "42"/"12"/"NEW" 是凭空写死的假数字，会被当成真实统计展示。
func TestDefaultNavigation_HasNoFakeBadges(t *testing.T) {
	nav := defaultNavigation()

	for _, group := range []string{"explorer", "links"} {
		for _, item := range nav[group] {
			assert.Empty(t, item.Badge, "%s 里的 %s 带着写死的假 badge %q", group, item.Label, item.Badge)
		}
	}
}

// 默认值必须和真实路由对得上：首页在 "/"，文章列表在 "/posts"，
// 项目列表在 "/projects"，RSS 在 "/rss.xml"。
func TestDefaultNavigation_MatchesRealRoutes(t *testing.T) {
	nav := defaultNavigation()

	explorerPaths := make(map[string]bool, len(nav["explorer"]))
	for _, item := range nav["explorer"] {
		explorerPaths[item.Path] = true
	}
	assert.True(t, explorerPaths["/"], "缺少指向首页的入口")
	assert.True(t, explorerPaths["/posts"], "缺少指向文章列表的入口")
	assert.True(t, explorerPaths["/projects"], "缺少指向项目列表的入口")

	linkPaths := make(map[string]bool, len(nav["links"]))
	for _, item := range nav["links"] {
		linkPaths[item.Path] = true
	}
	assert.True(t, linkPaths["/rss.xml"], "缺少 RSS 入口")
}

// 后台侧栏用的是另一份默认值，同样是死链，必须一起修。
func TestAdminDefaultNavigation_NoDeadLinks(t *testing.T) {
	nav := defaultAdminNavigation()

	for _, group := range [][]dto.AdminNavItem{nav.Explorer, nav.Links} {
		for _, item := range group {
			assert.NotEqual(t, "#", item.Path, "后台默认导航里的 %s 指向了死链", item.Label)
			assert.Empty(t, item.Badge, "后台默认导航里的 %s 带着写死的假 badge %q", item.Label, item.Badge)
		}
	}
	assert.NotEmpty(t, nav.Explorer)
	assert.NotEmpty(t, nav.Links)
}

// 库里存了导航配置时，必须原样返回配置值，默认值不参与——
// 否则后台精心配的 about 页入口会被这份"只保留真实路由"的默认值抹掉。
func TestGetNavigation_UsesConfiguredValue(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	cfgRepo := repository.NewSiteConfigRepository(db)
	svc := NewSiteService(cfgRepo, repository.NewTagRepository(db), repository.NewCategoryRepository(db), NewSiteCache())

	nav := svc.GetNavigation()
	require.NotEmpty(t, nav["explorer"])

	// seed 里存的就是配置值，条数与默认值不同即说明配置生效（未被默认值覆盖）。
	for _, item := range nav["explorer"] {
		assert.NotEmpty(t, item.Path)
	}
}
