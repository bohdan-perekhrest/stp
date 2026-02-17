package slide

type Slide struct {
	Data        []byte
	RenderImage bool
	FontSize    float64 // cached font size, 0 means not yet computed
}
