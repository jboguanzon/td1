package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type enemyManager struct {
	path          []rl.Vector2
	enemies       []*enemy
	bulletManager *bulletManager
}

func newEnemyManager(path []rl.Vector2, bulletManager *bulletManager) *enemyManager {
	return &enemyManager{
		path:          path,
		enemies:       []*enemy{},
		bulletManager: bulletManager,
	}
}

func (em *enemyManager) spawnEnemies(count int, health float32, speed float32) {
	for index := range count {
		em.enemies = append(em.enemies, newEnemy(em.path, index, health, speed))
	}
}

func (em *enemyManager) moveEnemies(dt float32) {
	for _, enemy := range em.enemies {
		enemy.move(dt)
	}
}

func (em *enemyManager) checkCollisions() {
	for _, enemy := range em.enemies {
		for _, bullet := range em.bulletManager.bullets {
			if rl.CheckCollisionCircles(enemy.getCenter(), enemy.sizeRadius, bullet.getCenter(), bullet.radius) {
				enemy.takeDamage(bullet.damage)
				bullet.destroy()
				break
			}
		}
	}
}

func (em *enemyManager) drawEnemies() {
	for _, enemy := range em.enemies {
		enemy.draw()
	}
}

func (em *enemyManager) cleanup() {
	var aliveEnemies []*enemy
	for _, enemy := range em.enemies {
		if enemy.alive {
			aliveEnemies = append(aliveEnemies, enemy)
		}
	}

	em.enemies = aliveEnemies
}

type enemy struct {
	health          float32
	position        rl.Vector2
	sizeRadius      float32
	speed           float32
	path            []rl.Vector2
	targetPathIndex int
	alive           bool
}

func newEnemy(path []rl.Vector2, spawnPathIndex int, health float32, speed float32) *enemy {

	return &enemy{
		health:          health,
		position:        path[spawnPathIndex],
		sizeRadius:      DefaultEnemyRadius,
		speed:           speed,
		path:            path,
		targetPathIndex: spawnPathIndex + 1,
		alive:           true,
	}
}

func (e *enemy) getCenter() rl.Vector2 {
	return rl.Vector2{
		X: e.position.X,
		Y: e.position.Y,
	}
}

func (e *enemy) move(dt float32) {
	if e.targetPathIndex >= len(e.path) {
		return
	}

	targetPosition := e.path[e.targetPathIndex]
	direction := rl.Vector2Subtract(targetPosition, e.position)
	distance := rl.Vector2Length(direction)

	move := rl.Vector2Scale(rl.Vector2Normalize(direction), e.speed*dt)

	if rl.Vector2Length(move) >= distance {
		e.position = targetPosition
		e.targetPathIndex += 1
	}
	e.position = rl.Vector2Add(e.position, move)
}

func (e *enemy) draw() {
	if e.health <= 0.0 {
		return
	}
	rl.DrawCircleV(e.position, e.sizeRadius, rl.Red)
}

func (e *enemy) takeDamage(damage float32) {
	e.health -= damage
	if e.health <= 0.0 {
		e.alive = false
	}
}
