(module
  (type (;0;) (func (param i32 i32 i32)))
  (type (;1;) (func (param i32 i32) (result i32)))
  (type (;2;) (func (param i32 i32 i32 i32 i32)))
  (type (;3;) (func (param i32 i32 i32 i32) (result i32)))
  (type (;4;) (func (param i32) (result i32)))
  (func $setTile (;0;) (type 0) (param $x i32) (param $y i32) (param $value i32)
    local.get $x
    i32.const 64
    i32.lt_u
    if (result i32)
      local.get $y
      i32.const 48
      i32.lt_u
    else
      i32.const 0
    end
    if
      local.get $y
      i32.const 64
      i32.mul
      local.get $x
      i32.add
      local.get $value
      i32.store8 offset=65536
    end
  )
  (func $getTile (;1;) (type 1) (param $x i32) (param $y i32) (result i32)
    local.get $x
    i32.const 64
    i32.ge_u
    if (result i32)
      i32.const 1
    else
      local.get $y
      i32.const 48
      i32.ge_u
    end
    if
      i32.const 1
      return
    end
    local.get $y
    i32.const 64
    i32.mul
    local.get $x
    i32.add
    i32.load8_u offset=65536
  )
  (func $fillRect (;2;) (type 2) (param $left i32) (param $top i32) (param $right i32) (param $bottom i32) (param $value i32)
    (local $y i32)
    (local $x i32)
    local.get $top
    local.set $y
    block
      loop
        local.get $y
        local.get $bottom
        i32.lt_u
        if (result i32)
          local.get $y
          i32.const 48
          i32.lt_u
        else
          i32.const 0
        end
        i32.eqz
        br_if 1
        local.get $left
        local.set $x
        block
          loop
            local.get $x
            local.get $right
            i32.lt_u
            if (result i32)
              local.get $x
              i32.const 64
              i32.lt_u
            else
              i32.const 0
            end
            i32.eqz
            br_if 1
            local.get $y
            i32.const 64
            i32.mul
            local.get $x
            i32.add
            local.get $value
            i32.store8 offset=65536
            local.get $x
            i32.const 1
            i32.add
            local.set $x
            br 0
          end
        end
        local.get $y
        i32.const 1
        i32.add
        local.set $y
        br 0
      end
    end
  )
  (func $findPath (;3;) (type 3) (param $startX i32) (param $startY i32) (param $goalX i32) (param $goalY i32) (result i32)
    (local $start i32)
    (local $goal i32)
    (local $index i32)
    (local $head i32)
    (local $tail i32)
    (local $found i32)
    (local $cell i32)
    (local $x i32)
    (local $y i32)
    (local $direction i32)
    (local $nextX i32)
    (local $nextY i32)
    (local $next i32)
    (local $length i32)
    (local $at i32)
    (local $slot i32)
    (local $cx i32)
    (local $cy i32)
    (local $d i32)
    (local $px i32)
    (local $py i32)
    (local $previous i32)
    local.get $startY
    i32.const 64
    i32.mul
    local.get $startX
    i32.add
    local.set $start
    local.get $goalY
    i32.const 64
    i32.mul
    local.get $goalX
    i32.add
    local.set $goal
    local.get $startX
    i32.const 64
    i32.ge_u
    if (result i32)
      i32.const 1
    else
      local.get $startY
      i32.const 48
      i32.ge_u
    end
    if (result i32)
      i32.const 1
    else
      local.get $goalX
      i32.const 64
      i32.ge_u
    end
    if (result i32)
      i32.const 1
    else
      local.get $goalY
      i32.const 48
      i32.ge_u
    end
    if
      i32.const 0
      return
    end
    local.get $start
    i32.load8_u offset=65536
    i32.const 1
    i32.eq
    if (result i32)
      i32.const 1
    else
      local.get $goal
      i32.load8_u offset=65536
      i32.const 1
      i32.eq
    end
    if
      i32.const 0
      return
    end
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        i32.const 3072
        i32.ge_u
        br_if 1
        local.get $index
        i32.const 1
        i32.shl
        i32.const 65535
        i32.store16 offset=68608
        local.get $index
        i32.const 1
        i32.add
        local.set $index
        br 0
      end
    end
    i32.const 0
    local.set $head
    i32.const 0
    local.set $tail
    local.get $tail
    i32.const 1
    i32.shl
    local.get $start
    i32.store16 offset=74752
    local.get $tail
    i32.const 1
    i32.add
    local.set $tail
    local.get $start
    i32.const 1
    i32.shl
    i32.const 0
    i32.store16 offset=68608
    i32.const 0
    local.set $found
    block
      loop
        local.get $head
        local.get $tail
        i32.ge_u
        br_if 1
        local.get $head
        i32.const 1
        i32.shl
        i32.load16_u offset=74752
        local.set $cell
        local.get $head
        i32.const 1
        i32.add
        local.set $head
        local.get $cell
        local.get $goal
        i32.eq
        if
          i32.const 1
          local.set $found
          br 2
        end
        local.get $cell
        i32.const 64
        i32.rem_u
        local.set $x
        local.get $cell
        i32.const 64
        i32.div_u
        local.set $y
        i32.const 0
        local.set $direction
        block
          loop
            local.get $direction
            i32.const 4
            i32.ge_u
            br_if 1
            local.get $x
            local.get $direction
            i32.const 2
            i32.shl
            i32.load offset=87040
            i32.add
            local.set $nextX
            local.get $y
            local.get $direction
            i32.const 2
            i32.shl
            i32.load offset=87056
            i32.add
            local.set $nextY
            local.get $direction
            i32.const 1
            i32.add
            local.set $direction
            local.get $nextX
            i32.const 0
            i32.lt_s
            if (result i32)
              i32.const 1
            else
              local.get $nextY
              i32.const 0
              i32.lt_s
            end
            if (result i32)
              i32.const 1
            else
              local.get $nextX
              i32.const 64
              i32.ge_s
            end
            if (result i32)
              i32.const 1
            else
              local.get $nextY
              i32.const 48
              i32.ge_s
            end
            if
              br 1
            end
            local.get $nextY
            i32.const 64
            i32.mul
            local.get $nextX
            i32.add
            local.set $next
            local.get $next
            i32.load8_u offset=65536
            i32.const 1
            i32.eq
            if (result i32)
              i32.const 1
            else
              local.get $next
              i32.const 1
              i32.shl
              i32.load16_u offset=68608
              i32.const 65535
              i32.ne
            end
            if
              br 1
            end
            local.get $next
            i32.const 1
            i32.shl
            local.get $cell
            i32.const 1
            i32.shl
            i32.load16_u offset=68608
            i32.const 1
            i32.add
            i32.store16 offset=68608
            local.get $tail
            i32.const 1
            i32.shl
            local.get $next
            i32.store16 offset=74752
            local.get $tail
            i32.const 1
            i32.add
            local.set $tail
            br 0
          end
        end
        br 0
      end
    end
    local.get $found
    i32.eqz
    if
      i32.const 0
      return
    end
    local.get $goal
    i32.const 1
    i32.shl
    i32.load16_u offset=68608
    i32.const 1
    i32.add
    local.set $length
    local.get $goal
    local.set $at
    local.get $length
    local.set $slot
    block
      loop
        local.get $slot
        i32.const 0
        i32.le_u
        br_if 1
        local.get $slot
        i32.const 1
        i32.sub
        local.set $slot
        local.get $slot
        i32.const 1
        i32.shl
        local.get $at
        i32.store16 offset=80896
        local.get $at
        local.get $start
        i32.eq
        if
          br 2
        end
        local.get $at
        i32.const 64
        i32.rem_u
        local.set $cx
        local.get $at
        i32.const 64
        i32.div_u
        local.set $cy
        i32.const 0
        local.set $d
        block
          loop
            local.get $d
            i32.const 4
            i32.ge_u
            br_if 1
            local.get $cx
            local.get $d
            i32.const 2
            i32.shl
            i32.load offset=87040
            i32.add
            local.set $px
            local.get $cy
            local.get $d
            i32.const 2
            i32.shl
            i32.load offset=87056
            i32.add
            local.set $py
            local.get $d
            i32.const 1
            i32.add
            local.set $d
            local.get $px
            i32.const 0
            i32.lt_s
            if (result i32)
              i32.const 1
            else
              local.get $py
              i32.const 0
              i32.lt_s
            end
            if (result i32)
              i32.const 1
            else
              local.get $px
              i32.const 64
              i32.ge_s
            end
            if (result i32)
              i32.const 1
            else
              local.get $py
              i32.const 48
              i32.ge_s
            end
            if
              br 1
            end
            local.get $py
            i32.const 64
            i32.mul
            local.get $px
            i32.add
            local.set $previous
            local.get $previous
            i32.const 1
            i32.shl
            i32.load16_u offset=68608
            i32.const 1
            i32.add
            local.get $at
            i32.const 1
            i32.shl
            i32.load16_u offset=68608
            i32.eq
            if
              local.get $previous
              local.set $at
              br 2
            end
            br 0
          end
        end
        br 0
      end
    end
    local.get $length
  )
  (func $pathCell (;4;) (type 4) (param $index i32) (result i32)
    local.get $index
    i32.const 1
    i32.shl
    i32.load16_u offset=80896
  )
  (func $countReachable (;5;) (type 1) (param $x i32) (param $y i32) (result i32)
    (local $reached i32)
    (local $index i32)
    (local $head i32)
    (local $tail i32)
    (local $cell i32)
    i32.const 0
    local.set $reached
    i32.const 0
    local.set $index
    local.get $x
    local.get $y
    local.get $x
    local.get $y
    call $findPath
    i32.eqz
    if
      i32.const 0
      return
    end
    block
      loop
        local.get $index
        i32.const 3072
        i32.ge_u
        br_if 1
        local.get $index
        i32.const 1
        i32.shl
        i32.const 65535
        i32.store16 offset=68608
        local.get $index
        i32.const 1
        i32.add
        local.set $index
        br 0
      end
    end
    i32.const 0
    local.set $head
    i32.const 1
    local.set $tail
    i32.const 74752
    local.get $y
    i32.const 64
    i32.mul
    local.get $x
    i32.add
    i32.store16
    local.get $y
    i32.const 64
    i32.mul
    local.get $x
    i32.add
    i32.const 1
    i32.shl
    i32.const 0
    i32.store16 offset=68608
    block
      loop
        local.get $head
        local.get $tail
        i32.ge_u
        br_if 1
        local.get $head
        i32.const 1
        i32.shl
        i32.load16_u offset=74752
        local.set $cell
        local.get $head
        i32.const 1
        i32.add
        local.set $head
        local.get $reached
        i32.const 1
        i32.add
        local.set $reached
        local.get $cell
        i32.const 64
        i32.rem_u
        i32.const 1
        i32.add
        i32.const 64
        i32.lt_u
        if (result i32)
          local.get $cell
          i32.const 1
          i32.add
          i32.load8_u offset=65536
          i32.const 1
          i32.ne
        else
          i32.const 0
        end
        if (result i32)
          local.get $cell
          i32.const 1
          i32.add
          i32.const 1
          i32.shl
          i32.load16_u offset=68608
          i32.const 65535
          i32.eq
        else
          i32.const 0
        end
        if
          local.get $cell
          i32.const 1
          i32.add
          i32.const 1
          i32.shl
          i32.const 0
          i32.store16 offset=68608
          local.get $tail
          i32.const 1
          i32.shl
          local.get $cell
          i32.const 1
          i32.add
          i32.store16 offset=74752
          local.get $tail
          i32.const 1
          i32.add
          local.set $tail
        end
        local.get $cell
        i32.const 64
        i32.rem_u
        i32.const 0
        i32.gt_u
        if (result i32)
          local.get $cell
          i32.const 1
          i32.sub
          i32.load8_u offset=65536
          i32.const 1
          i32.ne
        else
          i32.const 0
        end
        if (result i32)
          local.get $cell
          i32.const 1
          i32.sub
          i32.const 1
          i32.shl
          i32.load16_u offset=68608
          i32.const 65535
          i32.eq
        else
          i32.const 0
        end
        if
          local.get $cell
          i32.const 1
          i32.sub
          i32.const 1
          i32.shl
          i32.const 0
          i32.store16 offset=68608
          local.get $tail
          i32.const 1
          i32.shl
          local.get $cell
          i32.const 1
          i32.sub
          i32.store16 offset=74752
          local.get $tail
          i32.const 1
          i32.add
          local.set $tail
        end
        local.get $cell
        i32.const 64
        i32.add
        i32.const 3072
        i32.lt_u
        if (result i32)
          local.get $cell
          i32.const 64
          i32.add
          i32.load8_u offset=65536
          i32.const 1
          i32.ne
        else
          i32.const 0
        end
        if (result i32)
          local.get $cell
          i32.const 64
          i32.add
          i32.const 1
          i32.shl
          i32.load16_u offset=68608
          i32.const 65535
          i32.eq
        else
          i32.const 0
        end
        if
          local.get $cell
          i32.const 64
          i32.add
          i32.const 1
          i32.shl
          i32.const 0
          i32.store16 offset=68608
          local.get $tail
          i32.const 1
          i32.shl
          local.get $cell
          i32.const 64
          i32.add
          i32.store16 offset=74752
          local.get $tail
          i32.const 1
          i32.add
          local.set $tail
        end
        local.get $cell
        i32.const 64
        i32.ge_u
        if (result i32)
          local.get $cell
          i32.const 64
          i32.sub
          i32.load8_u offset=65536
          i32.const 1
          i32.ne
        else
          i32.const 0
        end
        if (result i32)
          local.get $cell
          i32.const 64
          i32.sub
          i32.const 1
          i32.shl
          i32.load16_u offset=68608
          i32.const 65535
          i32.eq
        else
          i32.const 0
        end
        if
          local.get $cell
          i32.const 64
          i32.sub
          i32.const 1
          i32.shl
          i32.const 0
          i32.store16 offset=68608
          local.get $tail
          i32.const 1
          i32.shl
          local.get $cell
          i32.const 64
          i32.sub
          i32.store16 offset=74752
          local.get $tail
          i32.const 1
          i32.add
          local.set $tail
        end
        br 0
      end
    end
    local.get $reached
  )
  (memory $memory (;0;) 2)
  (export "memory" (memory $memory))
  (export "setTile" (func $setTile))
  (export "getTile" (func $getTile))
  (export "fillRect" (func $fillRect))
  (export "findPath" (func $findPath))
  (export "pathCell" (func $pathCell))
  (export "countReachable" (func $countReachable))
  (data (;0;) (i32.const 87040) "\01\00\00\00\ff\ff\ff\ff\00\00\00\00\00\00\00\00\00\00\00\00\00\00\00\00\01\00\00\00\ff\ff\ff\ff")
)
