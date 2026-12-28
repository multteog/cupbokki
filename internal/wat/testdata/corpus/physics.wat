(module
  (type (;0;) (func (param f32 f32 f32 f32 f32) (result i32)))
  (type (;1;) (func (param i32 i32)))
  (type (;2;) (func (param f32)))
  (type (;3;) (func (param i32) (result f32)))
  (type (;4;) (func (result i32)))
  (type (;5;) (func (result f32)))
  (func $addBody (;0;) (type 0) (param $x f32) (param $y f32) (param $halfWidth f32) (param $halfHeight f32) (param $mass f32) (result i32)
    (local $body i32)
    (local f32 f32)
    global.get $bodyCount
    i32.const 256
    i32.ge_u
    if
      i32.const -1
      return
    end
    global.get $bodyCount
    i32.const 36
    i32.mul
    i32.const 65536
    i32.add
    local.set $body
    local.get $x
    local.get $y
    local.set 6
    local.set 7
    local.get $body
    local.get 7
    f32.store
    local.get $body
    local.get 6
    f32.store offset=4
    f32.const 0
    f32.const 0
    local.set 6
    local.set 7
    local.get $body
    local.get 7
    f32.store offset=8
    local.get $body
    local.get 6
    f32.store offset=12
    local.get $halfWidth
    local.get $halfHeight
    local.set 6
    local.set 7
    local.get $body
    local.get 7
    f32.store offset=16
    local.get $body
    local.get 6
    f32.store offset=20
    local.get $body
    f32.const 0.5
    f32.store offset=28
    local.get $mass
    f32.const 0
    f32.gt
    if
      local.get $body
      f32.const 1
      local.get $mass
      f32.div
      f32.store offset=24
      local.get $body
      i32.const 1
      i32.store offset=32
    else
      local.get $body
      f32.const 0
      f32.store offset=24
      local.get $body
      i32.const 3
      i32.store offset=32
    end
    global.get $bodyCount
    i32.const 1
    i32.add
    global.set $bodyCount
    global.get $bodyCount
    i32.const 1
    i32.sub
  )
  (func $resolve (;1;) (type 1) (param $a i32) (param $b i32)
    (local $delta.x f32)
    (local $delta.y f32)
    (local f32 f32 f32 f32)
    (local $overlapX f32)
    (local $overlapY f32)
    (local $normal.x f32)
    (local $normal.y f32)
    (local $depth f32)
    (local $totalInverse f32)
    (local $relative.x f32)
    (local $relative.y f32)
    (local $along f32)
    (local $restitution f32)
    (local $impulse f32)
    (local $push.x f32)
    (local $push.y f32)
    (local f32 f32)
    (local $correction.x f32)
    (local $correction.y f32)
    local.get $b
    f32.load
    local.get $b
    f32.load offset=4
    local.set 5
    local.set 4
    local.get $a
    f32.load
    local.get $a
    f32.load offset=4
    local.set 7
    local.set 6
    local.get 4
    local.get 6
    f32.sub
    local.get 5
    local.get 7
    f32.sub
    local.set $delta.y
    local.set $delta.x
    local.get $a
    f32.load offset=16
    local.get $b
    f32.load offset=16
    f32.add
    local.get $delta.x
    f32.abs
    f32.sub
    local.set $overlapX
    local.get $a
    f32.load offset=20
    local.get $b
    f32.load offset=20
    f32.add
    local.get $delta.y
    f32.abs
    f32.sub
    local.set $overlapY
    f32.const 0
    f32.const 0
    local.set $normal.y
    local.set $normal.x
    f32.const 0
    local.set $depth
    local.get $overlapX
    local.get $overlapY
    f32.lt
    if
      local.get $overlapX
      local.set $depth
      local.get $delta.x
      f32.const 0
      f32.lt
      if
        f32.const -1
        local.set $normal.x
      else
        f32.const 1
        local.set $normal.x
      end
    else
      local.get $overlapY
      local.set $depth
      local.get $delta.y
      f32.const 0
      f32.lt
      if
        f32.const -1
        local.set $normal.y
      else
        f32.const 1
        local.set $normal.y
      end
    end
    local.get $a
    f32.load offset=24
    local.get $b
    f32.load offset=24
    f32.add
    local.set $totalInverse
    local.get $totalInverse
    f32.const 0
    f32.eq
    if
      return
    end
    local.get $b
    f32.load offset=8
    local.get $b
    f32.load offset=12
    local.set 7
    local.set 6
    local.get $a
    f32.load offset=8
    local.get $a
    f32.load offset=12
    local.set 5
    local.set 4
    local.get 6
    local.get 4
    f32.sub
    local.get 7
    local.get 5
    f32.sub
    local.set $relative.y
    local.set $relative.x
    local.get $relative.x
    local.get $normal.x
    f32.mul
    local.get $relative.y
    local.get $normal.y
    f32.mul
    f32.add
    local.set $along
    local.get $along
    f32.const 0
    f32.gt
    if
      return
    end
    local.get $a
    f32.load offset=28
    local.get $b
    f32.load offset=28
    f32.min
    local.set $restitution
    f32.const 1
    local.get $restitution
    f32.add
    f32.neg
    local.get $along
    f32.mul
    local.get $totalInverse
    f32.div
    local.set $impulse
    local.get $normal.x
    local.get $impulse
    f32.mul
    local.get $normal.y
    local.get $impulse
    f32.mul
    local.set $push.y
    local.set $push.x
    local.get $a
    f32.load offset=8
    local.get $a
    f32.load offset=12
    local.set 5
    local.set 4
    local.get $a
    f32.load offset=24
    local.set 21
    local.get $push.x
    local.get 21
    f32.mul
    local.get $push.y
    local.get 21
    f32.mul
    local.set 7
    local.set 6
    local.get 4
    local.get 6
    f32.sub
    local.get 5
    local.get 7
    f32.sub
    local.set 21
    local.set 22
    local.get $a
    local.get 22
    f32.store offset=8
    local.get $a
    local.get 21
    f32.store offset=12
    local.get $b
    f32.load offset=8
    local.get $b
    f32.load offset=12
    local.set 7
    local.set 6
    local.get $b
    f32.load offset=24
    local.set 21
    local.get $push.x
    local.get 21
    f32.mul
    local.get $push.y
    local.get 21
    f32.mul
    local.set 5
    local.set 4
    local.get 6
    local.get 4
    f32.add
    local.get 7
    local.get 5
    f32.add
    local.set 21
    local.set 22
    local.get $b
    local.get 22
    f32.store offset=8
    local.get $b
    local.get 21
    f32.store offset=12
    local.get $depth
    local.get $totalInverse
    f32.div
    f32.const 0.8
    f32.mul
    local.set 21
    local.get $normal.x
    local.get 21
    f32.mul
    local.get $normal.y
    local.get 21
    f32.mul
    local.set $correction.y
    local.set $correction.x
    local.get $a
    f32.load
    local.get $a
    f32.load offset=4
    local.set 5
    local.set 4
    local.get $a
    f32.load offset=24
    local.set 21
    local.get $correction.x
    local.get 21
    f32.mul
    local.get $correction.y
    local.get 21
    f32.mul
    local.set 7
    local.set 6
    local.get 4
    local.get 6
    f32.sub
    local.get 5
    local.get 7
    f32.sub
    local.set 21
    local.set 22
    local.get $a
    local.get 22
    f32.store
    local.get $a
    local.get 21
    f32.store offset=4
    local.get $b
    f32.load
    local.get $b
    f32.load offset=4
    local.set 7
    local.set 6
    local.get $b
    f32.load offset=24
    local.set 21
    local.get $correction.x
    local.get 21
    f32.mul
    local.get $correction.y
    local.get 21
    f32.mul
    local.set 5
    local.set 4
    local.get 6
    local.get 4
    f32.add
    local.get 7
    local.get 5
    f32.add
    local.set 21
    local.set 22
    local.get $b
    local.get 22
    f32.store
    local.get $b
    local.get 21
    f32.store offset=4
    global.get $contactCount
    i32.const 1
    i32.add
    global.set $contactCount
  )
  (func $step (;2;) (type 2) (param $dt f32)
    (local $index i32)
    (local $body i32)
    (local f32 f32 f32 f32 f32 f32)
    (local $first i32)
    (local $second i32)
    (local $a i32)
    (local $b i32)
    i32.const 0
    local.set $index
    i32.const 0
    global.set $contactCount
    block
      loop
        local.get $index
        global.get $bodyCount
        i32.ge_u
        br_if 1
        local.get $index
        i32.const 36
        i32.mul
        i32.const 65536
        i32.add
        local.set $body
        local.get $body
        i32.load offset=32
        i32.const 2
        i32.and
        i32.eqz
        if
          local.get $body
          local.get $body
          f32.load offset=12
          f32.const 9.81
          local.get $dt
          f32.mul
          f32.add
          f32.store offset=12
          local.get $body
          f32.load
          local.get $body
          f32.load offset=4
          local.set 4
          local.set 3
          local.get $body
          f32.load offset=8
          local.get $body
          f32.load offset=12
          local.set 6
          local.set 5
          local.get 5
          local.get $dt
          f32.mul
          local.get 6
          local.get $dt
          f32.mul
          local.set 6
          local.set 5
          local.get 3
          local.get 5
          f32.add
          local.get 4
          local.get 6
          f32.add
          local.set 7
          local.set 8
          local.get $body
          local.get 8
          f32.store
          local.get $body
          local.get 7
          f32.store offset=4
        end
        local.get $index
        i32.const 1
        i32.add
        local.set $index
        br 0
      end
    end
    i32.const 0
    local.set $first
    block
      loop
        local.get $first
        global.get $bodyCount
        i32.ge_u
        br_if 1
        local.get $first
        i32.const 1
        i32.add
        local.set $second
        block
          loop
            local.get $second
            global.get $bodyCount
            i32.ge_u
            br_if 1
            local.get $first
            i32.const 36
            i32.mul
            i32.const 65536
            i32.add
            local.set $a
            local.get $second
            i32.const 36
            i32.mul
            i32.const 65536
            i32.add
            local.set $b
            local.get $a
            f32.load
            local.get $b
            f32.load
            f32.sub
            f32.abs
            local.set 7
            local.get $a
            f32.load offset=4
            local.get $b
            f32.load offset=4
            f32.sub
            f32.abs
            local.set 8
            local.get 7
            local.get $a
            f32.load offset=16
            local.get $b
            f32.load offset=16
            f32.add
            f32.lt
            if (result i32)
              local.get 8
              local.get $a
              f32.load offset=20
              local.get $b
              f32.load offset=20
              f32.add
              f32.lt
            else
              i32.const 0
            end
            if
              local.get $a
              local.get $b
              call $resolve
            end
            local.get $second
            i32.const 1
            i32.add
            local.set $second
            br 0
          end
        end
        local.get $first
        i32.const 1
        i32.add
        local.set $first
        br 0
      end
    end
  )
  (func $positionX (;3;) (type 3) (param $index i32) (result f32)
    local.get $index
    i32.const 36
    i32.mul
    f32.load offset=65536
  )
  (func $positionY (;4;) (type 3) (param $index i32) (result f32)
    local.get $index
    i32.const 36
    i32.mul
    f32.load offset=65540
  )
  (func $contacts (;5;) (type 4) (result i32)
    global.get $contactCount
  )
  (func $kineticEnergy (;6;) (type 5) (result f32)
    (local $total f32)
    (local $index i32)
    (local $body i32)
    (local f32 f32 f32 f32)
    f32.const 0
    local.set $total
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        global.get $bodyCount
        i32.ge_u
        br_if 1
        local.get $index
        i32.const 36
        i32.mul
        i32.const 65536
        i32.add
        local.set $body
        local.get $body
        f32.load offset=24
        f32.const 0
        f32.gt
        if
          local.get $total
          f32.const 0.5
          local.get $body
          f32.load offset=8
          local.get $body
          f32.load offset=12
          local.set 4
          local.set 3
          local.get $body
          f32.load offset=8
          local.get $body
          f32.load offset=12
          local.set 6
          local.set 5
          local.get 3
          local.get 5
          f32.mul
          local.get 4
          local.get 6
          f32.mul
          f32.add
          f32.mul
          local.get $body
          f32.load offset=24
          f32.div
          f32.add
          local.set $total
        end
        local.get $index
        i32.const 1
        i32.add
        local.set $index
        br 0
      end
    end
    local.get $total
  )
  (memory $memory (;0;) 2)
  (global $bodyCount (;0;) (mut i32) (i32.const 0))
  (global $contactCount (;1;) (mut i32) (i32.const 0))
  (export "memory" (memory $memory))
  (export "addBody" (func $addBody))
  (export "step" (func $step))
  (export "positionX" (func $positionX))
  (export "positionY" (func $positionY))
  (export "contacts" (func $contacts))
  (export "kineticEnergy" (func $kineticEnergy))
)
