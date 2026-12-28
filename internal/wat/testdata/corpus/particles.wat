(module
  (type (;0;) (func (param i32)))
  (type (;1;) (func (param f32 f32 i32 i32) (result i32)))
  (type (;2;) (func (param i32 i32 f32 f32)))
  (type (;3;) (func (param i32 i32) (result i32)))
  (type (;4;) (func (param f32)))
  (type (;5;) (func (result i32)))
  (type (;6;) (func (result f32)))
  (func $reseed (;0;) (type 0) (param $value i32)
    local.get $value
    i32.const 1
    i32.or
    global.set $seed
  )
  (func $emit (;1;) (type 1) (param $x f32) (param $y f32) (param $amount i32) (param $kind i32) (result i32)
    (local $made i32)
    (local $p i32)
    (local f32 f32)
    i32.const 0
    local.set $made
    block
      loop
        local.get $made
        local.get $amount
        i32.lt_u
        if (result i32)
          global.get $liveCount
          i32.const 2048
          i32.lt_u
        else
          i32.const 0
        end
        i32.eqz
        br_if 1
        global.get $liveCount
        i32.const 5
        i32.shl
        i32.const 65536
        i32.add
        local.set $p
        local.get $p
        local.get $x
        f32.store
        local.get $p
        local.get $y
        f32.store offset=4
        local.get $p
        f32.const -1
        local.set 6
        f32.const 1
        local.set 7
        local.get 6
        local.get 7
        local.get 6
        f32.sub
        global.get $seed
        global.get $seed
        i32.const 13
        i32.shl
        i32.xor
        global.set $seed
        global.get $seed
        global.get $seed
        i32.const 17
        i32.shr_u
        i32.xor
        global.set $seed
        global.get $seed
        global.get $seed
        i32.const 5
        i32.shl
        i32.xor
        global.set $seed
        global.get $seed
        i32.const 8
        i32.shr_u
        f32.convert_i32_u
        f32.const 5.9604645e-08
        f32.mul
        f32.mul
        f32.add
        f32.store offset=8
        local.get $p
        f32.const -2
        local.set 7
        f32.const 0
        local.set 6
        local.get 7
        local.get 6
        local.get 7
        f32.sub
        global.get $seed
        global.get $seed
        i32.const 13
        i32.shl
        i32.xor
        global.set $seed
        global.get $seed
        global.get $seed
        i32.const 17
        i32.shr_u
        i32.xor
        global.set $seed
        global.get $seed
        global.get $seed
        i32.const 5
        i32.shl
        i32.xor
        global.set $seed
        global.get $seed
        i32.const 8
        i32.shr_u
        f32.convert_i32_u
        f32.const 5.9604645e-08
        f32.mul
        f32.mul
        f32.add
        f32.store offset=12
        local.get $p
        f32.const 0.5
        local.set 6
        f32.const 2
        local.set 7
        local.get 6
        local.get 7
        local.get 6
        f32.sub
        global.get $seed
        global.get $seed
        i32.const 13
        i32.shl
        i32.xor
        global.set $seed
        global.get $seed
        global.get $seed
        i32.const 17
        i32.shr_u
        i32.xor
        global.set $seed
        global.get $seed
        global.get $seed
        i32.const 5
        i32.shl
        i32.xor
        global.set $seed
        global.get $seed
        i32.const 8
        i32.shr_u
        f32.convert_i32_u
        f32.const 5.9604645e-08
        f32.mul
        f32.mul
        f32.add
        f32.store offset=16
        local.get $p
        f32.const 1
        local.set 7
        f32.const 4
        local.set 6
        local.get 7
        local.get 6
        local.get 7
        f32.sub
        global.get $seed
        global.get $seed
        i32.const 13
        i32.shl
        i32.xor
        global.set $seed
        global.get $seed
        global.get $seed
        i32.const 17
        i32.shr_u
        i32.xor
        global.set $seed
        global.get $seed
        global.get $seed
        i32.const 5
        i32.shl
        i32.xor
        global.set $seed
        global.get $seed
        i32.const 8
        i32.shr_u
        f32.convert_i32_u
        f32.const 5.9604645e-08
        f32.mul
        f32.mul
        f32.add
        f32.store offset=20
        local.get $p
        i32.const -16777216
        global.get $seed
        global.get $seed
        i32.const 13
        i32.shl
        i32.xor
        global.set $seed
        global.get $seed
        global.get $seed
        i32.const 17
        i32.shr_u
        i32.xor
        global.set $seed
        global.get $seed
        global.get $seed
        i32.const 5
        i32.shl
        i32.xor
        global.set $seed
        global.get $seed
        i32.const 16777215
        i32.and
        i32.or
        i32.store offset=24
        local.get $p
        local.get $kind
        i32.store8 offset=28
        local.get $p
        i32.const 1
        i32.store8 offset=29
        global.get $liveCount
        i32.const 1
        i32.add
        global.set $liveCount
        local.get $made
        i32.const 1
        i32.add
        local.set $made
        br 0
      end
    end
    local.get $made
  )
  (func $update (;2;) (type 2) (param $particles.address i32) (param $particles.length i32) (param $dt f32) (param $gravity f32)
    (local $index i32)
    (local $p i32)
    (local $alpha i32)
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        local.get $particles.length
        i32.ge_u
        br_if 1
        local.get $index
        i32.const 5
        i32.shl
        local.get $particles.address
        i32.add
        local.set $p
        local.get $p
        i32.load8_u offset=29
        if
          local.get $p
          local.get $p
          f32.load offset=12
          local.get $gravity
          local.get $dt
          f32.mul
          f32.add
          f32.store offset=12
          local.get $p
          local.get $p
          f32.load
          local.get $p
          f32.load offset=8
          local.get $dt
          f32.mul
          f32.add
          f32.store
          local.get $p
          local.get $p
          f32.load offset=4
          local.get $p
          f32.load offset=12
          local.get $dt
          f32.mul
          f32.add
          f32.store offset=4
          local.get $p
          local.get $p
          f32.load offset=16
          local.get $dt
          f32.sub
          f32.store offset=16
          local.get $p
          i32.load8_u offset=28
          i32.const 1
          i32.eq
          if
            local.get $p
            local.get $p
            f32.load offset=20
            f32.const 0.98
            f32.mul
            f32.store offset=20
          else
            local.get $p
            i32.load8_u offset=28
            i32.const 2
            i32.eq
            if
              local.get $p
              local.get $p
              f32.load offset=8
              f32.const 0.95
              f32.mul
              f32.store offset=8
              local.get $p
              local.get $p
              f32.load offset=12
              f32.const 0.95
              f32.mul
              f32.store offset=12
            end
          end
          local.get $p
          f32.load offset=16
          f32.const 0
          f32.le
          if (result i32)
            i32.const 1
          else
            local.get $p
            f32.load offset=4
            f32.const 600
            f32.gt
          end
          if (result i32)
            i32.const 1
          else
            local.get $p
            f32.load
            f32.const 0
            f32.lt
          end
          if (result i32)
            i32.const 1
          else
            local.get $p
            f32.load
            f32.const 800
            f32.gt
          end
          if
            local.get $p
            i32.const 0
            i32.store8 offset=29
          else
            local.get $p
            f32.load offset=16
            f32.const 1
            f32.min
            f32.const 255
            f32.mul
            i32.trunc_sat_f32_u
            local.set $alpha
            local.get $p
            local.get $p
            i32.load offset=24
            i32.const 16777215
            i32.and
            local.get $alpha
            i32.const 24
            i32.shl
            i32.or
            i32.store offset=24
          end
        end
        local.get $index
        i32.const 1
        i32.add
        local.set $index
        br 0
      end
    end
  )
  (func $compact (;3;) (type 3) (param $particles.address i32) (param $particles.length i32) (result i32)
    (local $write i32)
    (local $read i32)
    (local i32 i32)
    i32.const 0
    local.set $write
    i32.const 0
    local.set $read
    block
      loop
        local.get $read
        local.get $particles.length
        i32.ge_u
        br_if 1
        local.get $read
        i32.const 5
        i32.shl
        local.get $particles.address
        i32.add
        i32.load8_u offset=29
        if
          local.get $write
          local.get $read
          i32.ne
          if
            local.get $write
            i32.const 5
            i32.shl
            local.get $particles.address
            i32.add
            local.set 4
            local.get $read
            i32.const 5
            i32.shl
            local.get $particles.address
            i32.add
            local.set 5
            local.get 4
            local.get 5
            i32.const 32
            memory.copy
          end
          local.get $write
          i32.const 1
          i32.add
          local.set $write
        end
        local.get $read
        i32.const 1
        i32.add
        local.set $read
        br 0
      end
    end
    local.get $write
  )
  (func $tick (;4;) (type 4) (param $dt f32)
    (local $live.address i32)
    (local $live.length i32)
    i32.const 65536
    global.get $liveCount
    local.set $live.length
    local.set $live.address
    local.get $live.address
    local.get $live.length
    local.get $dt
    f32.const 9.81
    call $update
    local.get $live.address
    local.get $live.length
    call $compact
    global.set $liveCount
  )
  (func $count (;5;) (type 5) (result i32)
    global.get $liveCount
  )
  (func $data (;6;) (type 5) (result i32)
    i32.const 65536
  )
  (func $stride (;7;) (type 5) (result i32)
    i32.const 32
  )
  (func $fillVertices (;8;) (type 3) (param $out.address i32) (param $out.length i32) (result i32)
    (local $index i32)
    (local $written i32)
    (local $p i32)
    i32.const 0
    local.set $index
    i32.const 0
    local.set $written
    block
      loop
        local.get $index
        global.get $liveCount
        i32.lt_u
        if (result i32)
          local.get $written
          i32.const 4
          i32.add
          local.get $out.length
          i32.le_u
        else
          i32.const 0
        end
        i32.eqz
        br_if 1
        local.get $index
        i32.const 5
        i32.shl
        i32.const 65536
        i32.add
        local.set $p
        local.get $written
        i32.const 2
        i32.shl
        local.get $out.address
        i32.add
        local.get $p
        f32.load
        f32.store
        local.get $written
        i32.const 1
        i32.add
        i32.const 2
        i32.shl
        local.get $out.address
        i32.add
        local.get $p
        f32.load offset=4
        f32.store
        local.get $written
        i32.const 2
        i32.add
        i32.const 2
        i32.shl
        local.get $out.address
        i32.add
        local.get $p
        f32.load offset=20
        f32.store
        local.get $written
        i32.const 3
        i32.add
        i32.const 2
        i32.shl
        local.get $out.address
        i32.add
        local.get $p
        i32.load offset=24
        f32.reinterpret_i32
        f32.store
        local.get $written
        i32.const 4
        i32.add
        local.set $written
        local.get $index
        i32.const 1
        i32.add
        local.set $index
        br 0
      end
    end
    local.get $written
  )
  (func $averageLife (;9;) (type 6) (result f32)
    (local $total f32)
    (local $index i32)
    global.get $liveCount
    i32.eqz
    if
      f32.const 0
      return
    end
    f32.const 0
    local.set $total
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        global.get $liveCount
        i32.ge_u
        br_if 1
        local.get $total
        local.get $index
        i32.const 5
        i32.shl
        f32.load offset=65552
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
    global.get $liveCount
    f32.convert_i32_u
    f32.div
  )
  (memory $memory (;0;) 2)
  (global $liveCount (;0;) (mut i32) (i32.const 0))
  (global $seed (;1;) (mut i32) (i32.const 305419896))
  (export "memory" (memory $memory))
  (export "reseed" (func $reseed))
  (export "emit" (func $emit))
  (export "tick" (func $tick))
  (export "count" (func $count))
  (export "data" (func $data))
  (export "stride" (func $stride))
  (export "fillVertices" (func $fillVertices))
  (export "averageLife" (func $averageLife))
)
