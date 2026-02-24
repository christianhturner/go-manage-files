package styles

import "charm.land/lipgloss/v2"

var globalStyle *lipgloss.Style

func GetStyle() lipgloss.Style {
	if globalStyle == nil {
		style := GenerateGlobalStyle()
		globalStyle = &style
	}
	return *globalStyle
}

// Likely useful for things that can be reliably re-used like color to be set
// and used acrossed components, but other things may be specific to a particular model
// We could have defaults, and when we determine that modification is required for something
// like border size, padding, etc. We have a style along the lines of GetFileManagerStyle
// which overrides elements that require modification.
//
// Global style shouldn't be modified, and should store the constant values, and a copy
// of the style will be made with modifications and returned with the GetModelStyle func
// for the particular module

func GenerateGlobalStyle() lipgloss.Style {
	style := lipgloss.NewStyle()
	style.Background(lipgloss.Alpha)

	// size
	// style.Height(i int)
	// style.MaxHeight(i int)
	// style.MaxWidth(i int)
	// style.Width(i int)
	// style.Margin(i int); MarginLeft
	// style.Padding(i int); PaddingRight

	// lipglossPosition: lipgloss.Bottom; lipgloss.Top; lipgloss.Left; lipgloss.right; lipgloss.Center
	// style.Align(p lipgloss.Position)
	// stle.AlignHorizontal
	// style.AlignVertical

	// lipgloss.RGBColor { r uint32, g uint32, b uint32, a uint32 }
	// lipgloss.Black; lipgloss.Red (constant color values)
	// style.Background(color.Color); color from lipgloss.color
	// style.Foreground(color.Color)

	// style.Border; BorderRight; BorderLeft; BorderTop; BorderBottom
	// Each above has a BorderBackground; BorderForeground; BorderRightBackground;

	// Attribute props exists like
	// style.Blink; Bold; Faint; Italic; Inline; strikethrough; StrikethroughSpaces;
	// underline
	//
	// style.unset***; get***; set*** exists for most props
	return style
}
