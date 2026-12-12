package game

type Game struct {
	Map [][]*Cell
}

type Cell struct {
	Alive  int
	Shares int
}

func (c *Cell) Update() {
	if c.Shares == 3 {
		c.Alive = 1
	} else if c.Alive != 1 || c.Shares != 2 {
		c.Alive = -1
	}
}

func (g *Game) Update() {
	oldState := deepCopyMap(g.Map)

	for _, row := range g.Map {
		for _, col := range row {
			col.Update()
		}
	}

	g.CalcShares(oldState)
}

// WARNING
// This func is AI generated
func (g *Game) Copy() *Game {
	if g == nil {
		return nil
	}

	dst := &Game{}
	if g.Map == nil {
		return dst
	}

	dst.Map = make([][]*Cell, len(g.Map))
	for i, row := range g.Map {
		if row == nil {
			continue
		}

		dst.Map[i] = make([]*Cell, len(row))
		for j, cell := range row {
			if cell != nil {
				cellCopy := *cell
				dst.Map[i][j] = &cellCopy
			}
		}
	}

	return dst
}

func deepCopyMap(src [][]*Cell) [][]*Cell {
	dst := make([][]*Cell, len(src))

	for i, srcRow := range src {
		dst[i] = append([]*Cell(nil), srcRow...)
	}

	return dst
}
