import SpriteKit

class GameScene: SKScene {
    
    override func didMove(to view: SKView) {
        backgroundColor = SKColor(white: 0.07, alpha: 1.0)
        createExplosion(at: CGPoint(x: frame.midX, y: frame.midY))
    }
    
    func createExplosion(at position: CGPoint) {
        // 1. 衝撃波リング
        let shockwave = SKShapeNode(circleOfRadius: 10)
        shockwave.position = position
        shockwave.strokeColor = SKColor(red: 1.0, green: 0.85, blue: 0.65, alpha: 0.9)
        shockwave.lineWidth = 8
        shockwave.fillColor = .clear
        shockwave.blendMode = .add
        shockwave.zPosition = 2
        addChild(shockwave)
        
        let expand = SKAction.scale(to: 16.0, duration: 0.35)
        expand.timingMode = .easeOut
        let fadeWave = SKAction.fadeOut(withDuration: 0.35)
        shockwave.run(SKAction.sequence([SKAction.group([expand, fadeWave]), .removeFromParent()]))
        
        // 2. 煙パーティクル
        for _ in 0..<40 {
            let radius = CGFloat.random(in: 10...20)
            let smoke = SKShapeNode(circleOfRadius: radius)
            smoke.position = CGPoint(
                x: position.x + CGFloat.random(in: -15...15),
                y: position.y + CGFloat.random(in: -15...15)
            )
            let gray = CGFloat.random(in: 0.25...0.45)
            smoke.fillColor = SKColor(white: gray, alpha: 0.45)
            smoke.strokeColor = .clear
            smoke.zPosition = 1 // 火花より奥に配置
            addChild(smoke)
            
            let angle = CGFloat.random(in: 0...(2 * .pi))
            let dist = CGFloat.random(in: 20...90)
            // 放射状の拡散 ＋ 上昇気流(+40)
            let moveVec = CGVector(dx: cos(angle) * dist, dy: sin(angle) * dist + 40)
            
            let duration = Double.random(in: 1.0...1.8)
            let move = SKAction.move(by: moveVec, duration: duration)
            move.timingMode = .easeOut
            let grow = SKAction.scale(to: 2.2, duration: duration)
            let fadeSmoke = SKAction.fadeOut(withDuration: duration)
            
            let group = SKAction.group([move, grow, fadeSmoke])
            smoke.run(SKAction.sequence([group, .removeFromParent()]))
        }
        
        // 3. 火花パーティクル
        for _ in 0..<100 {
            let radius = CGFloat.random(in: 2...6)
            let spark = SKShapeNode(circleOfRadius: radius)
            spark.position = position
            spark.strokeColor = .clear
            spark.blendMode = .add
            spark.zPosition = 3 // 最前面で発光
            spark.fillColor = SKColor(
                red: 1.0,
                green: CGFloat.random(in: 0.1...0.8),
                blue: 0.0,
                alpha: 1.0
            )
            addChild(spark)
            
            let angle = CGFloat.random(in: 0...(2 * .pi))
            let speed = CGFloat.random(in: 100...450)
            
            let body = SKPhysicsBody(circleOfRadius: radius)
            body.velocity = CGVector(dx: cos(angle) * speed, dy: sin(angle) * speed)
            body.linearDamping = 1.8
            body.collisionBitMask = 0
            spark.physicsBody = body
            
            let duration = Double.random(in: 0.5...1.1)
            let fade = SKAction.fadeOut(withDuration: duration)
            let scale = SKAction.scale(to: 0.1, duration: duration)
            spark.run(SKAction.sequence([SKAction.group([fade, scale]), .removeFromParent()]))
        }
    }
    
    #if os(iOS)
    override func touchesBegan(_ touches: Set<UITouch>, with event: UIEvent?) {
        guard let touch = touches.first else { return }
        createExplosion(at: touch.location(in: self))
    }
    #endif
    
    #if os(macOS)
    override func mouseDown(with event: NSEvent) {
        createExplosion(at: event.location(in: self))
    }
    #endif
}
