package theme

import "github.com/egoist/mygo/ui"

// SwissLight returns the light palette built on Swiss paper neutrals and Pantone 2027 Aqua Splash (14-4812) + Deep Teal (17-5117).
func SwissLight() ColorPalette {
	return ColorPalette{
		Name: "Swiss Paper (Light)",

		Canvas:  ui.Hex("#F6F8FA"),
		Surface: ui.Hex("#FFFFFF"),
		Subtle:  ui.Hex("#EEF2F4"),
		Hover:   ui.Hex("#E5ECEF"),
		Pressed: ui.Hex("#DAE3E7"),
		Inverse: ui.Hex("#111618"),

		BorderHairline: ui.Hex("#D8E0E4"),
		BorderStrong:   ui.Hex("#9BAAB1"),

		TextPrimary:   ui.Hex("#111618"),
		TextSecondary: ui.Hex("#48565D"),
		TextMuted:     ui.Hex("#708088"),
		TextInverse:   ui.Hex("#FFFFFF"),

		BrandPrimary:      ui.Hex("#286669"), // Pantone 17-5117 Deep Teal
		BrandPrimaryHover: ui.Hex("#1F5255"),
		BrandPrimaryPress: ui.Hex("#173F42"),
		BrandPrimaryText:  ui.Hex("#FFFFFF"),
		Aqua:              ui.Hex("#7EC8CC"), // Pantone 14-4812 Aqua Splash
		AquaSoft:          ui.Hex("#E3F4F5"),
		AquaInk:           ui.Hex("#17494C"),

		Danger:       ui.Hex("#B84A52"), // Pantone 16-1617 derivative
		DangerHover:  ui.Hex("#9C3A42"),
		DangerSoft:   ui.Hex("#F9EBEC"),
		DangerBorder: ui.Hex("#E5B9BD"),

		Warning:       ui.Hex("#9A7428"), // Pantone 14-1026 derivative
		WarningSoft:   ui.Hex("#F8F2E4"),
		WarningBorder: ui.Hex("#E2CFA3"),

		Success:       ui.Hex("#3D7A47"), // Pantone 13-0331 derivative
		SuccessSoft:   ui.Hex("#EAF4EC"),
		SuccessBorder: ui.Hex("#B6D7BC"),

		MoveAccent: ui.Hex("#5E5C9E"), // Pantone 16-3823 derivative
		MoveSoft:   ui.Hex("#EFEFF8"),
		MoveBorder: ui.Hex("#C4C3E3"),

		FocusRing: ui.Hex("#286669"),
		Scrim:     ui.RGBA(17, 22, 24, 0.42),
		Shadow:    ui.RGBA(17, 22, 24, 0.14),
	}
}

// SwissDark returns the dark obsidian palette where Pantone 14-4812 Aqua Splash serves as the primary interactive accent.
func SwissDark() ColorPalette {
	return ColorPalette{
		Name: "Swiss Obsidian (Dark)",

		Canvas:  ui.Hex("#0E1315"),
		Surface: ui.Hex("#151C1F"),
		Subtle:  ui.Hex("#1C2529"),
		Hover:   ui.Hex("#232F34"),
		Pressed: ui.Hex("#2B3940"),
		Inverse: ui.Hex("#EFF4F6"),

		BorderHairline: ui.Hex("#28353B"),
		BorderStrong:   ui.Hex("#4A5E67"),

		TextPrimary:   ui.Hex("#EFF4F6"),
		TextSecondary: ui.Hex("#A9B8BF"),
		TextMuted:     ui.Hex("#768890"),
		TextInverse:   ui.Hex("#0E1315"),

		BrandPrimary:      ui.Hex("#7EC8CC"), // Pantone 14-4812 Aqua Splash
		BrandPrimaryHover: ui.Hex("#96D5D8"),
		BrandPrimaryPress: ui.Hex("#66B4B8"),
		BrandPrimaryText:  ui.Hex("#0E1315"),
		Aqua:              ui.Hex("#7EC8CC"),
		AquaSoft:          ui.Hex("#172E30"),
		AquaInk:           ui.Hex("#9DE0E4"),

		Danger:       ui.Hex("#E0868C"),
		DangerHover:  ui.Hex("#EA9CA1"),
		DangerSoft:   ui.Hex("#351E20"),
		DangerBorder: ui.Hex("#6E393E"),

		Warning:       ui.Hex("#D4B46A"),
		WarningSoft:   ui.Hex("#302818"),
		WarningBorder: ui.Hex("#66542F"),

		Success:       ui.Hex("#8FC27A"),
		SuccessSoft:   ui.Hex("#1D2F20"),
		SuccessBorder: ui.Hex("#3B6040"),

		MoveAccent: ui.Hex("#A09CD4"),
		MoveSoft:   ui.Hex("#242338"),
		MoveBorder: ui.Hex("#4B4978"),

		FocusRing: ui.Hex("#7EC8CC"),
		Scrim:     ui.RGBA(0, 0, 0, 0.65),
		Shadow:    ui.RGBA(0, 0, 0, 0.45),
	}
}
