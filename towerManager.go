package main

import (
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type towerManager struct {
	towers        []*tower
	enemyManager  *enemyManager
	bulletManager *bulletManager
}

func newTowerManager(enemyManager *enemyManager, bulletManager *bulletManager) *towerManager {
	return &towerManager{
		towers:        []*tower{},
		enemyManager:  enemyManager,
		bulletManager: bulletManager,
	}
}

func (tm *towerManager) addTower(position rl.Vector2) {
	tm.towers = append(tm.towers, newTower(position, tm.bulletManager))
}

func (tm *towerManager) moveTowers() {
	for _, tower := range tm.towers {
		tower.move(tm.enemyManager.enemies)
	}
}

func (tm *towerManager) drawTowers() {
	for _, tower := range tm.towers {
		tower.draw()
	}
}

type tower struct {
	position       rl.Vector2
	rotation       float32
	rotationSpeed  float32
	size           rl.Vector2
	attackDamage   float32
	attackRange    float32
	attackInterval time.Duration
	lastAttackTime time.Time
	target         enemy
	bulletManager  *bulletManager
}

func newTower(position rl.Vector2, bulletManager *bulletManager) *tower {
	return &tower{
		position:       position,
		rotation:       0.0,
		rotationSpeed:  100.0,
		size:           rl.Vector2{X: 40.0, Y: 40.0},
		attackDamage:   1.0,
		attackRange:    100.0,
		attackInterval: time.Duration(250) * time.Millisecond,
		bulletManager:  bulletManager,
	}
}

func (t *tower) getBodyRect() rl.Rectangle {
	return rl.Rectangle{
		X:      t.position.X,
		Y:      t.position.Y,
		Width:  t.size.X,
		Height: t.size.Y,
	}
}

func (t *tower) getTurretRect() rl.Rectangle {
	return rl.Rectangle{
		X:      t.position.X,
		Y:      t.position.Y,
		Width:  t.size.X / 4,
		Height: t.size.Y,
	}
}

func (t *tower) getTurretOrigin() rl.Vector2 {
	turretRect := t.getTurretRect()
	return rl.Vector2{
		X: turretRect.X,
		Y: turretRect.Y,
	}
}

func (t *tower) getTurretEndpoint() rl.Vector2 {
	turretRect := t.getTurretRect()
	turretOrigin := t.getTurretOrigin()
	turretEnd := rl.NewVector2(turretOrigin.X, turretOrigin.Y+turretRect.Height)

	return rl.Vector2Add(rl.Vector2Rotate(rl.Vector2Subtract(turretEnd, turretOrigin), rl.Deg2rad*t.rotation), turretOrigin)
}

func (t *tower) getTurretDirection() rl.Vector2 {
	turretOrigin := t.getTurretOrigin()
	turrentEndpoint := t.getTurretEndpoint()

	return rl.Vector2Normalize(rl.Vector2Subtract(turrentEndpoint, turretOrigin))
}

func (t *tower) move(enemies []*enemy) {
	for i := len(enemies) - 1; i >= 0; i-- {
		enemy := enemies[i]
		if rl.CheckCollisionCircles(t.getTurretOrigin(), t.attackRange, enemy.getCenter(), enemy.sizeRadius) {
			direction := rl.Vector2Subtract(t.getTurretOrigin(), enemy.getCenter())
			angle := rl.Vector2Angle(rl.NewVector2(0.0, -1.0), direction) * rl.Rad2deg
			t.rotation = angle
			t.target = *enemy
			t.attack()
			break
		}
	}
}

func (t *tower) attack() {
	if time.Since(t.lastAttackTime) > t.attackInterval {
		t.lastAttackTime = time.Now()
		t.bulletManager.spawnBullet(t.getTurretEndpoint(), t.getTurretDirection(), 5)
	}
}

func (t *tower) draw() {
	// range
	rl.DrawCircle(int32(t.position.X), int32(t.position.Y), float32(t.attackRange), rl.NewColor(200, 200, 200, 100))

	// body
	bodyRect := t.getBodyRect()
	rl.DrawRectanglePro(bodyRect, rl.Vector2{X: t.size.X / 2, Y: t.size.Y / 2}, 0.0, rl.DarkBrown)

	// turret
	turretRect := t.getTurretRect()
	rl.DrawRectanglePro(turretRect, rl.Vector2{X: turretRect.Width / 2, Y: 0.0}, t.rotation, rl.Brown)

	// // laser
	// rl.DrawLineV(t.getTurretOrigin(), t.target.getCenter(), rl.Blue)
}
