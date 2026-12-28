(module
  (type (;0;) (func (param v128 v128) (result v128)))
  (type (;1;) (func (param i32 v128) (result v128)))
  (type (;2;) (func (param i32)))
  (type (;3;) (func (param i32 f32 f32 f32)))
  (type (;4;) (func (param i32 f32)))
  (type (;5;) (func))
  (type (;6;) (func (result i32)))
  (type (;7;) (func (param i32) (result f32)))
  (type (;8;) (func (param i32 f32) (result i32)))
  (func $cross (;0;) (type 0) (param $a v128) (param $b v128) (result v128)
    (local $p v128)
    (local $q v128)
    (local $c v128)
    local.get $a
    local.get $a
    i8x16.shuffle 4 5 6 7 8 9 10 11 0 1 2 3 12 13 14 15
    local.set $p
    local.get $b
    local.get $b
    i8x16.shuffle 4 5 6 7 8 9 10 11 0 1 2 3 12 13 14 15
    local.set $q
    local.get $a
    local.get $q
    f32x4.mul
    local.get $p
    local.get $b
    f32x4.mul
    f32x4.sub
    local.set $c
    local.get $c
    local.get $c
    i8x16.shuffle 4 5 6 7 8 9 10 11 0 1 2 3 12 13 14 15
  )
  (func $transform (;1;) (type 1) (param $m i32) (param $v v128) (result v128)
    local.get $m
    v128.load align=1
    local.get $v
    f32x4.extract_lane 0
    f32x4.splat
    f32x4.mul
    local.get $m
    v128.load offset=16 align=1
    local.get $v
    f32x4.extract_lane 1
    f32x4.splat
    f32x4.mul
    f32x4.add
    local.get $m
    v128.load offset=32 align=1
    local.get $v
    f32x4.extract_lane 2
    f32x4.splat
    f32x4.mul
    f32x4.add
    local.get $m
    v128.load offset=48 align=1
    local.get $v
    f32x4.extract_lane 3
    f32x4.splat
    f32x4.mul
    f32x4.add
  )
  (func $identity (;2;) (type 2) (param $index i32)
    (local $m i32)
    local.get $index
    i32.const 6
    i32.shl
    i32.const 65536
    i32.add
    local.set $m
    local.get $m
    v128.const i32x4 0x3f800000 0x00000000 0x00000000 0x00000000
    v128.store align=1
    local.get $m
    v128.const i32x4 0x00000000 0x3f800000 0x00000000 0x00000000
    v128.store offset=16 align=1
    local.get $m
    v128.const i32x4 0x00000000 0x00000000 0x3f800000 0x00000000
    v128.store offset=32 align=1
    local.get $m
    v128.const i32x4 0x00000000 0x00000000 0x00000000 0x3f800000
    v128.store offset=48 align=1
  )
  (func $translate (;3;) (type 3) (param $index i32) (param $x f32) (param $y f32) (param $z f32)
    local.get $index
    i32.const 6
    i32.shl
    v128.const i32x4 0x00000000 0x00000000 0x00000000 0x3f800000
    local.get $x
    f32x4.replace_lane 0
    local.get $y
    f32x4.replace_lane 1
    local.get $z
    f32x4.replace_lane 2
    v128.store offset=65584 align=1
  )
  (func $scaleMatrix (;4;) (type 4) (param $index i32) (param $s f32)
    (local $m i32)
    (local $factor v128)
    local.get $index
    i32.const 6
    i32.shl
    i32.const 65536
    i32.add
    local.set $m
    local.get $s
    f32x4.splat
    local.set $factor
    local.get $m
    local.get $m
    v128.load align=1
    local.get $factor
    f32x4.mul
    v128.store align=1
    local.get $m
    local.get $m
    v128.load offset=16 align=1
    local.get $factor
    f32x4.mul
    v128.store offset=16 align=1
    local.get $m
    local.get $m
    v128.load offset=32 align=1
    local.get $factor
    f32x4.mul
    v128.store offset=32 align=1
  )
  (func $combine (;5;) (type 5)
    (local i32 i32 i32)
    i32.const 65664
    local.set 0
    i32.const 65536
    local.set 1
    i32.const 65600
    local.set 2
    local.get 0
    local.get 1
    local.get 2
    v128.load align=1
    call $transform
    v128.store align=1
    local.get 0
    local.get 1
    local.get 2
    v128.load offset=16 align=1
    call $transform
    v128.store offset=16 align=1
    local.get 0
    local.get 1
    local.get 2
    v128.load offset=32 align=1
    call $transform
    v128.store offset=32 align=1
    local.get 0
    local.get 1
    local.get 2
    v128.load offset=48 align=1
    call $transform
    v128.store offset=48 align=1
  )
  (func $positionBuffer (;6;) (type 6) (result i32)
    i32.const 65728
  )
  (func $velocityBuffer (;7;) (type 6) (result i32)
    i32.const 69824
  )
  (func $integrate (;8;) (type 4) (param $count i32) (param $dt f32)
    (local $step v128)
    (local $gravity v128)
    (local $damping v128)
    (local $index i32)
    (local $v v128)
    (local $p v128)
    local.get $dt
    f32x4.splat
    local.set $step
    v128.const i32x4 0x00000000 0xc11cf5c3 0x00000000 0x00000000
    local.set $gravity
    v128.const i32x4 0x3f7d70a4 0x3f7d70a4 0x3f7d70a4 0x3f7d70a4
    local.set $damping
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        i32.const 4
        i32.add
        local.get $count
        i32.const 4
        i32.mul
        i32.gt_u
        br_if 1
        local.get $index
        i32.const 2
        i32.shl
        i32.const 69824
        i32.add
        v128.load align=1
        local.set $v
        local.get $index
        i32.const 2
        i32.shl
        i32.const 65728
        i32.add
        v128.load align=1
        local.set $p
        local.get $v
        local.get $gravity
        local.get $step
        f32x4.mul
        f32x4.add
        local.get $damping
        f32x4.mul
        local.set $v
        local.get $p
        local.get $v
        local.get $step
        f32x4.mul
        f32x4.add
        local.set $p
        local.get $index
        i32.const 2
        i32.shl
        i32.const 69824
        i32.add
        local.get $v
        v128.store align=1
        local.get $index
        i32.const 2
        i32.shl
        i32.const 65728
        i32.add
        local.get $p
        v128.store align=1
        local.get $index
        i32.const 4
        i32.add
        local.set $index
        br 0
      end
    end
  )
  (func $transformAll (;9;) (type 2) (param $count i32)
    (local $index i32)
    (local $at i32)
    (local $p v128)
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        local.get $count
        i32.ge_u
        br_if 1
        local.get $index
        i32.const 4
        i32.mul
        i32.const 2
        i32.shl
        i32.const 65728
        i32.add
        local.set $at
        local.get $at
        v128.load align=1
        local.set $p
        local.get $at
        i32.const 65664
        local.get $p
        call $transform
        v128.store align=1
        local.get $index
        i32.const 1
        i32.add
        local.set $index
        br 0
      end
    end
  )
  (func $sumLengths (;10;) (type 7) (param $count i32) (result f32)
    (local $total f32)
    (local $index i32)
    (local $p v128)
    (local $n v128)
    (local v128 f32 v128)
    f32.const 0
    local.set $total
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        local.get $count
        i32.ge_u
        br_if 1
        local.get $index
        i32.const 4
        i32.mul
        i32.const 2
        i32.shl
        i32.const 65728
        i32.add
        v128.load align=1
        local.set $p
        local.get $p
        v128.const i32x4 0x00000000 0x3f800000 0x00000000 0x00000000
        call $cross
        local.set 5
        block (result v128)
          local.get 5
          local.get 5
          f32x4.mul
          local.set 7
          local.get 7
          f32x4.extract_lane 0
          local.get 7
          f32x4.extract_lane 1
          f32.add
          local.get 7
          f32x4.extract_lane 2
          f32.add
          f32.sqrt
          local.set 6
          local.get 6
          f32.const 0
          f32.eq
          if
            local.get 5
            br 1
          end
          local.get 5
          local.get 6
          f32x4.splat
          f32x4.div
        end
        local.set $n
        local.get $total
        local.get $p
        local.get $p
        f32x4.mul
        local.set 5
        local.get 5
        f32x4.extract_lane 0
        local.get 5
        f32x4.extract_lane 1
        f32.add
        local.get 5
        f32x4.extract_lane 2
        f32.add
        f32.sqrt
        local.get $n
        f32x4.extract_lane 0
        f32.add
        f32.add
        local.set $total
        local.get $index
        i32.const 1
        i32.add
        local.set $index
        br 0
      end
    end
    local.get $total
  )
  (func $countInside (;11;) (type 8) (param $count i32) (param $radius f32) (result i32)
    (local $limit v128)
    (local $inside i32)
    (local $index i32)
    (local $p v128)
    (local v128)
    local.get $radius
    local.get $radius
    f32.mul
    f32x4.splat
    local.set $limit
    i32.const 0
    local.set $inside
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        local.get $count
        i32.ge_u
        br_if 1
        local.get $index
        i32.const 4
        i32.mul
        i32.const 2
        i32.shl
        i32.const 65728
        i32.add
        v128.load align=1
        local.set $p
        local.get $p
        local.get $p
        f32x4.mul
        local.set 6
        local.get 6
        f32x4.extract_lane 0
        local.get 6
        f32x4.extract_lane 1
        f32.add
        local.get 6
        f32x4.extract_lane 2
        f32.add
        local.get $limit
        f32x4.extract_lane 0
        f32.lt
        if
          local.get $inside
          i32.const 1
          i32.add
          local.set $inside
        end
        local.get $index
        i32.const 1
        i32.add
        local.set $index
        br 0
      end
    end
    local.get $inside
  )
  (memory $memory (;0;) 2)
  (export "memory" (memory $memory))
  (export "identity" (func $identity))
  (export "translate" (func $translate))
  (export "scaleMatrix" (func $scaleMatrix))
  (export "combine" (func $combine))
  (export "positionBuffer" (func $positionBuffer))
  (export "velocityBuffer" (func $velocityBuffer))
  (export "integrate" (func $integrate))
  (export "transformAll" (func $transformAll))
  (export "sumLengths" (func $sumLengths))
  (export "countInside" (func $countInside))
)
