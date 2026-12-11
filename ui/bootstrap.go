package ui

// The first launch: no instance to open, so the window says what the app is and
// offers the two ways in. The canvas draws this as a centred card on the page
// colour — not a full-screen wizard, because an operator who has not made up
// their mind yet should not be led through steps.

import (
	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
)

// bootstrapView is that screen.
func (a *App) bootstrapView(p palette) {
	l := a.language()
	u.Column().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)), s.MinHeight(0),
		s.Background(p.Surface)).Children(func() {
		a.shell(p, func() {
			u.Column().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
				s.Align(s.Center), s.Justify(s.Center),
				s.Padding(24)).Children(func() {
				u.Column().Style(s.Width(bootstrapCardW), s.Padding(28, 32), s.Gap(16),
					s.Background(p.Panel), s.Radius(cardRadius),
					s.BorderWidth(1), s.BorderColor(p.Hairline)).Children(func() {
					u.Text(i18n.T(l, i18n.BootstrapTitle)).Style(s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
					u.Text(i18n.T(l, i18n.BootstrapHint)).Style(s.FontSize(typeLabel), s.TextColor(p.TextMuted))

					a.bootstrapChoice(p, l, i18n.BootstrapStation, i18n.BootstrapStationHint, true)
					a.bootstrapChoice(p, l, i18n.BootstrapMaster, i18n.BootstrapMasterHint, false)

					// A window that has been used before lists what it opened last, so
					// the operator can go back to it rather than rebuilding it.
					if recent := a.instances.List(); len(recent) > 0 {
						u.Text(i18n.T(l, i18n.BootstrapRecent)).Style(s.FontSize(typeLabel), s.FontWeight(s.Bold),
							s.TextColor(p.TextMuted), s.Padding(8, 0, 0, 0))
						for _, inst := range recent {
							b := u.ButtonBase().Label(inst.Spec.Name).Style(s.Width(s.Percent(100)), s.Height(rowHeight), s.Radius(fieldRadius),
								s.Padding(0, 10), s.Align(s.Center), s.Gap(8))
							b.Children(func() {
								u.Row().Style(s.Width(6), s.Height(6), s.NoShrink(true), s.Radius(3),
									s.Background(instanceInk(inst, p)))
								u.Text(inst.Spec.Name).Style(s.FontSize(typeData), s.TextColor(p.Text),
									s.SingleLine(true), s.Ellipsis("…"), s.Grow(1))
								u.Text(inst.Endpoint).Style(s.FontSize(typeHint),
									s.TextColor(p.TextMuted), s.NoShrink(true))
							})
							b.OnClick(func() { a.openInstance(inst.ID) })
						}
					}
				})
			})
		})
	})
}

// bootstrapChoice is one of the two ways in: a card that says what it builds and
// opens the wizard on the role it names.
func (a *App) bootstrapChoice(p palette, l i18n.Lang, title, desc i18n.Key, station bool) {
	b := u.ButtonBase().Label(i18n.T(l, title)).Style(s.Width(s.Percent(100)), s.Padding(12, 14), s.Gap(6),
		s.Radius(fieldRadius), s.Align(s.Center),
		s.BorderWidth(1), s.BorderColor(p.Hairline), s.Background(p.Sunken)).Children(func() {
		u.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(2)).Children(func() {
			u.Text(i18n.T(l, title)).Style(s.FontSize(typeCaption), s.FontWeight(s.Bold), s.TextColor(p.Text))
			u.Text(i18n.T(l, desc)).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted))
		})
	})
	b.OnClick(func() {
		role := instance.Master
		if station {
			role = instance.Slave
		}
		a.openWizardFor(role)
	})
}

// bootstrapCardW is the card's width: wide enough for the longest description at
// the body size, narrow enough not to span a 1440 window.
const bootstrapCardW = 460
