package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.InitWindow(DefaultPathCellWidth*int32(len(gameMap[0])), DefaultPathCellHeight*int32(len(gameMap)), "td1")
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)

	camera := rl.Camera2D{Zoom: 1.0}

	pathManager := newPathManager()
	path := pathManager.constructPath()

	bulletManager := newBulletManager()

	enemyManager := newEnemyManager(path, bulletManager)
	enemyManager.spawnEnemies(6, 100.0, 100.0)

	towerManager := newTowerManager(enemyManager, bulletManager)
	// towerManager.addTower(rl.Vector2{X: path[5].X, Y: path[5].Y - 60.0})

	// towerManager.addTower(rl.Vector2{X: path[11].X, Y: path[11].Y + 60.0})
	// towerManager.addTower(rl.Vector2{X: path[18].X, Y: path[18].Y + 60.0})
	// towerManager.addTower(rl.Vector2{X: path[23].X, Y: path[23].Y + 60.0})

	towerManager.addTower(rl.Vector2{X: path[33].X, Y: path[33].Y - 60.0})

	for !rl.WindowShouldClose() {
		dt := rl.GetFrameTime()

		enemyManager.moveEnemies(dt)
		bulletManager.moveBullets(dt)
		towerManager.moveTowers()

		rl.BeginDrawing()
		rl.BeginMode2D(camera)
		rl.ClearBackground(rl.DarkGray)

		pathManager.drawPath()
		towerManager.drawTowers()
		enemyManager.drawEnemies()

		bulletManager.drawBullets()

		enemyManager.checkCollisions()

		rl.EndMode2D()
		rl.DrawFPS(10, 10)
		rl.EndDrawing()

		bulletManager.cleanup()
		enemyManager.cleanup()
	}
}
