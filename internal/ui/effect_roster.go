package ui

import (
	"context"
	"log"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

type overlayRoster struct {
	config *theme.EffectConfig
}

func (r *overlayRoster) Names() []string {
	if r == nil || r.config == nil {
		return nil
	}
	return r.config.Effects
}

func (m *effectManager) rosterNames(roster *overlayRoster, urls courtroom.URLBuilder, folder string) []string {
	names := roster.Names()
	out := m.nameScratch[:0]
	for _, name := range names {
		if !m.isMissing(urls, name, folder) {
			out = append(out, name)
		}
	}
	m.nameScratch = out
	return out
}

func (m *effectManager) roster(folder string) *overlayRoster {
	urls := m.app.activeState().urls
	char := m.app.activeCharName()
	folder = strings.TrimSpace(folder)
	origin := urls.Origin()
	key := m.rosterMemoKey
	if !m.rosterMemoValid || m.rosterMemoOrigin != origin || m.rosterMemoChar != char || m.rosterMemoFolder != folder {
		key = origin + "|" + char + "|" + strings.ToLower(folder)
		m.rosterMemoOrigin, m.rosterMemoChar, m.rosterMemoFolder, m.rosterMemoKey = origin, char, folder, key
		m.rosterMemoValid = true
	}
	if roster, ok := m.rosters[key]; ok {
		return roster
	}
	if _, loading := m.rosterLoading[key]; loading {
		return nil
	}
	if len(m.rosterLoading) >= maxEffectRosterLoads {
		return nil
	}
	if len(m.rosters) >= maxEffectRosters {
		m.rosters = make(map[string]*overlayRoster, maxEffectRosters)
	}
	result := uikit.NewAsyncResult[effectRosterLoad](m.app.async, m.app.asyncWake)
	m.rosterLoading[key] = result
	manager := m.app.d.Media
	result.Start("effect config", func(ctx context.Context) (effectRosterLoad, error) {
		return readEffectRoster(ctx, manager, urls, char, folder, assets.RawFile)
	})
	return nil
}

func readEffectRoster(ctx context.Context, manager *media.Manager, urls courtroom.URLBuilder, char, folder string, readFile rawFileReader) (effectRosterLoad, error) {
	var problems []theme.Problem
	if char != "" {
		config, configProblems, ok := readEffectConfigFile(ctx, manager, urls.CharacterEffectConfig(char), readFile)
		problems = append(problems, configProblems...)
		if ok {
			return effectRosterLoad{roster: &overlayRoster{config: config}, problems: problems}, nil
		}
	}
	if folder != "" {
		config, configProblems, ok := readEffectConfigFile(ctx, manager, urls.EffectConfigDocument(folder), readFile)
		problems = append(problems, configProblems...)
		if ok {
			return effectRosterLoad{roster: &overlayRoster{config: config}, problems: problems}, nil
		}
	}
	files := newMediaDocumentFS(ctx, manager, func(file string) string { return urls.LegacyEffectDocument(folder, "", file) }, readFile)
	effects, config, legacyProblems := theme.ReadLegacyEffects(files)
	problems = append(problems, legacyProblems...)
	if len(config.Effects) != 0 || len(effects) != 0 {
		return effectRosterLoad{roster: &overlayRoster{config: config}, problems: problems}, nil
	}
	config, stockProblems := theme.ReadStockEffectConfig()
	problems = append(problems, stockProblems...)
	if config == nil {
		log.Printf("ui: stock effect config: %v", problems)
		return effectRosterLoad{problems: problems}, nil
	}
	return effectRosterLoad{roster: &overlayRoster{config: config}, problems: problems}, nil
}

func readEffectConfigFile(ctx context.Context, manager *media.Manager, url string, readFile rawFileReader) (*theme.EffectConfig, []theme.Problem, bool) {
	if url == "" {
		return nil, nil, false
	}
	files := newMediaDocumentFS(ctx, manager, func(file string) string {
		if file == "effects.json" {
			return url
		}
		return ""
	}, readFile)
	opened, err := files.Open("effects.json")
	if err != nil {
		return nil, nil, false
	}
	_ = opened.Close()
	config, problems := theme.ReadEffectConfig(files)
	if chatboxProblemsFail(problems) {
		return nil, problems, false
	}
	return config, problems, true
}
