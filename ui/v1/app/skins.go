package app

import (
	"fmt"
	"slices"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/core/skins"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/ui/v1/overlay"
	"github.com/sushantpadha/crazyspotify/ui/v1/settingsmenu"
)

// Skins in the settings menu: the Skin row steps through them, "Save as skin"
// asks for a name. Called from settings.go, which stays thin.

const skinNameOverlayID = "skin-name"

// stepSkin applies the next (dir 1) or previous skin live.
func (m *Model) stepSkin(dir int) tea.Cmd {
	skipped, err := skins.Step(dir)
	m.skinResult(skipped, err)
	return m.skinApplied()
}

// skinResult shows one notice: the failure if there is one, else what was skipped.
func (m *Model) skinResult(skipped []string, err error) {
	switch {
	case err != nil:
		logger.Log.Warn().Err(err).Msg("applying a skin failed")
		m.showError("Couldn't switch skin, see the log")
	case len(skipped) > 0:
		text := "Skipped " + skipped[0]
		if n := len(skipped) - 1; n > 0 {
			text += fmt.Sprintf(" (+%d more)", n)
		}
		m.showNotice(text)
	}
}

// skinApplied is settingsApplied for a change of skin. The art is read again,
// as the file behind skin:<name> may be a new one.
func (m *Model) skinApplied() tea.Cmd {
	if a := m.artFeature(); a != nil {
		a.own.forget()
	}
	return m.settingsApplied()
}

// dropSkinColors runs before the Theme row changes, so that the new theme is
// not hidden under the colours the skin set.
func (m *Model) dropSkinColors() {
	if _, err := skins.DropSkinColors(); err != nil {
		logger.Log.Warn().Err(err).Msg("dropping skin colours failed")
		m.showError("Couldn't save settings")
	}
}

// openSkinName asks for the name to save the current look under.
func (m *Model) openSkinName() {
	m.openOverlay(overlay.New(overlay.Config{
		ID: skinNameOverlayID, Title: "Save as skin", Prompt: "Name:", Hint: "enter save  esc back",
	}))
}

func (m *Model) skinMsg(msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case overlay.CloseMsg:
		if msg.Overlay == skinNameOverlayID && m.overlay == nil {
			m.openOverlay(settingsmenu.New())
		}
		return nil, msg.Overlay == skinNameOverlayID
	case overlay.InputMsg:
		if msg.Overlay != skinNameOverlayID {
			return nil, false
		}
		if !m.overlayOpen(skinNameOverlayID) { // a second enter
			return nil, true
		}
		name, err := skins.NormalizeName(msg.Text)
		switch {
		case err != nil:
			m.showError(err.Error())
		case slices.Contains(skins.Builtins(), name):
			m.showError(name + " is a built-in skin")
		case skins.Exists(name):
			m.overlay.Ask("Replace skin "+name+"?", overlay.Row{ID: name})
		default:
			return m.saveSkin(name), true
		}
		return nil, true
	case overlay.ConfirmMsg:
		if msg.Overlay != skinNameOverlayID {
			return nil, false
		}
		if msg.Yes && m.overlayOpen(skinNameOverlayID) {
			return m.saveSkin(msg.Row.ID), true
		}
		return nil, true
	}
	return nil, false
}

// saveSkin stores the current look as name and makes it the applied skin.
func (m *Model) saveSkin(name string) tea.Cmd {
	if err := skins.Save(name, skins.FromConfig(utils.GetConfig())); err != nil {
		logger.Log.Warn().Err(err).Str("skin", name).Msg("saving a skin failed")
		m.showError("Couldn't save the skin, see the log")
		return nil // the prompt stays
	}
	err := skins.Adopt(name)
	m.closeOverlay()
	m.openOverlay(settingsmenu.New())
	if err != nil {
		m.skinResult(nil, err)
	} else {
		m.showNotice("Saved skin " + name)
	}
	return m.skinApplied()
}
