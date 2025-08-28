package main

import rl "github.com/gen2brain/raylib-go/raylib"

const (
	DefaultPathCellWidth  int32 = 60
	DefaultPathCellHeight int32 = 60

	DefaultEnemyRadius float32 = 10.0
)

var (
	startingCell = rl.Vector2{X: 0, Y: 1}
)

var gameMap [][]int32 = [][]int32{
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{1, 1, 1, 0, 0, 1, 1, 1, 1, 0},
	{0, 0, 1, 0, 0, 1, 0, 0, 1, 0},
	{0, 0, 1, 1, 1, 1, 0, 0, 1, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 1, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 1, 0},
	{0, 1, 1, 1, 1, 1, 1, 1, 1, 0},
	{0, 1, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 1, 1, 1, 1, 1, 1, 1, 1, 1},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
}
