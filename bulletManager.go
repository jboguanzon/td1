package main

import rl "github.com/gen2brain/raylib-go/raylib"

type bulletManager struct {
	bullets []*bullet
}

func newBulletManager() *bulletManager {
	return &bulletManager{
		bullets: []*bullet{},
	}
}

func (bm *bulletManager) spawnBullet(position rl.Vector2, direction rl.Vector2, radius float32) {
	bm.bullets = append(bm.bullets, newBullet(position, direction, radius))
}

func (bm *bulletManager) moveBullets(dt float32) {
	for _, bullet := range bm.bullets {
		bullet.move(dt)
	}
}

func (bm *bulletManager) drawBullets() {
	for _, bullet := range bm.bullets {
		bullet.draw()
	}
}

func (bm *bulletManager) cleanup() {
	var activeBullets []*bullet
	for _, bullet := range bm.bullets {
		if bullet.destroyed {
			continue
		}
		activeBullets = append(activeBullets, bullet)
	}

	bm.bullets = activeBullets
}

type bullet struct {
	position  rl.Vector2
	direction rl.Vector2
	radius    float32
	speed     float32
	damage    float32
	destroyed bool
}

func newBullet(position rl.Vector2, direction rl.Vector2, radius float32) *bullet {
	return &bullet{
		position:  position,
		direction: direction,
		radius:    radius,
		speed:     500.0,
		damage:    5.0,
		destroyed: false,
	}
}

func (b *bullet) getCenter() rl.Vector2 {
	return rl.Vector2{
		X: b.position.X,
		Y: b.position.Y,
	}
}

func (b *bullet) destroy() {
	b.destroyed = true
}

func (b *bullet) move(dt float32) {
	move := rl.Vector2Scale(rl.Vector2Normalize(b.direction), b.speed*dt)
	b.position = rl.Vector2Add(b.position, move)
}

func (b *bullet) draw() {
	rl.DrawCircleV(b.position, b.radius, rl.Blue)
}
