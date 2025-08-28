package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type pathManager struct{}

func newPathManager() *pathManager {
	return &pathManager{}
}

func (pm *pathManager) constructPath() []rl.Vector2 {
	pathIndices := []rl.Vector2{startingCell}
	for {
		currentCell := pathIndices[len(pathIndices)-1]
		// fmt.Printf("currentCell: %f %f\n", currentCell.X, currentCell.Y)

		var adjacentCells []rl.Vector2
		// north cell
		adjacentCells = append(adjacentCells, rl.Vector2{X: currentCell.X, Y: currentCell.Y - 1})
		// east cell
		adjacentCells = append(adjacentCells, rl.Vector2{X: currentCell.X + 1, Y: currentCell.Y})
		// south cell
		adjacentCells = append(adjacentCells, rl.Vector2{X: currentCell.X, Y: currentCell.Y + 1})
		// west cell
		adjacentCells = append(adjacentCells, rl.Vector2{X: currentCell.X - 1, Y: currentCell.Y})

		newCell := true
		for _, adjacentCell := range adjacentCells {
			// fmt.Printf("adjacentCell: %f %f\n", adjacentCell.X, adjacentCell.Y)
			if adjacentCell.X < 0 || adjacentCell.X >= float32(len(gameMap[0])) {
				continue
			}
			if adjacentCell.Y < 0 || adjacentCell.Y >= float32(len(gameMap)) {
				continue
			}

			if gameMap[int(adjacentCell.Y)][int(adjacentCell.X)] == 0 {
				// fmt.Println("no path here")
				continue
			}

			newCell = true
			for _, visitedCell := range pathIndices {
				if adjacentCell.X == visitedCell.X && adjacentCell.Y == visitedCell.Y {
					newCell = false
					break
				}
			}

			// fmt.Printf("newCell: %t\n", newCell)

			if newCell {
				pathIndices = append(pathIndices, adjacentCell)
				break
			}
		}

		if !newCell {
			break
		}
	}

	// for _, v := range pathIndices {
	// 	fmt.Printf("%f %f\n", v.X, v.Y)
	// }

	var path []rl.Vector2
	for _, cell := range pathIndices {
		originX := int32(cell.X) * DefaultPathCellWidth
		originY := int32(cell.Y) * DefaultPathCellHeight
		centerX := float32(originX) + float32(DefaultPathCellWidth)/2.0
		centerY := float32(originY) + float32(DefaultPathCellHeight)/2.0
		path = append(path, rl.Vector2{X: centerX, Y: centerY})
	}

	return path
}

func (pm *pathManager) drawPath() {
	for rowIndex, row := range gameMap {
		for colIndex, col := range row {
			if col == 1 {
				originX := int32(colIndex) * DefaultPathCellWidth
				originY := int32(rowIndex) * DefaultPathCellHeight
				rl.DrawRectangle(originX, originY, DefaultPathCellWidth, DefaultPathCellHeight, rl.Beige)
				// rl.DrawText(fmt.Sprintf("%d,%d", originX, originY), originX, originY, 14, rl.NewColor(255, 255, 255, 128))
			}
		}
	}
}
