package f64_cmplx

// View ist eine Ansicht der komplexen Zahlenebene mit einem bestimmten
// Anzeigebereich, einem Mittelpunkt und einer bestimmten Anzahl Iterationen.
//
type c128View struct {
	x, y float64
    w float64
    it int
}

// Erstellt eine neue, leere View ohne definierten Bereich oder Mittelpunkt.
//
func NewView() (*c128View) {
    return &c128View{}
}

// Definiert die Parameter der View.
//
func (v *c128View) SetValues(x, y, w float64, it int) {
    v.x, v.y, v.w, v.it = x, y, w, it
}

func (v *c128View) Values() (x, y, w float64, it int) {
    return v.x, v.y, v.w, v.it
}
