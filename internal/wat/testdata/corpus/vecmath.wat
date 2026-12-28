(module
  (type (;0;) (func (param i32 f32 f32 f32) (result f32 f32 f32)))
  (type (;1;) (func (param i32 i32 i32)))
  (type (;2;) (func (param f32 f32 f32 f32 f32 f32 f32 f32) (result f32 f32 f32 f32)))
  (type (;3;) (func (param f32 f32 f32 f32 f32 f32 f32) (result f32 f32 f32)))
  (type (;4;) (func (param i32 f32 f32 f32)))
  (type (;5;) (func (param i32 i32 f32 f32 f32)))
  (type (;6;) (func (param f32 f32 f32 f32)))
  (type (;7;) (func))
  (type (;8;) (func (param i32 f32) (result f32)))
  (type (;9;) (func (param i32) (result f32)))
  (func $transform (;0;) (type 0) (param $m i32) (param $v.x f32) (param $v.y f32) (param $v.z f32) (result f32 f32 f32)
    (local f32 f32 f32)
    local.get $m
    f32.load
    local.get $m
    f32.load offset=4
    local.get $m
    f32.load offset=8
    local.set 6
    local.set 5
    local.set 4
    local.get 4
    local.get $v.x
    f32.mul
    local.get 5
    local.get $v.y
    f32.mul
    f32.add
    local.get 6
    local.get $v.z
    f32.mul
    f32.add
    local.get $m
    f32.load offset=12
    local.get $m
    f32.load offset=16
    local.get $m
    f32.load offset=20
    local.set 6
    local.set 5
    local.set 4
    local.get 4
    local.get $v.x
    f32.mul
    local.get 5
    local.get $v.y
    f32.mul
    f32.add
    local.get 6
    local.get $v.z
    f32.mul
    f32.add
    local.get $m
    f32.load offset=24
    local.get $m
    f32.load offset=28
    local.get $m
    f32.load offset=32
    local.set 6
    local.set 5
    local.set 4
    local.get 4
    local.get $v.x
    f32.mul
    local.get 5
    local.get $v.y
    f32.mul
    f32.add
    local.get 6
    local.get $v.z
    f32.mul
    f32.add
  )
  (func $multiply (;1;) (type 1) (param $out i32) (param $left i32) (param $right i32)
    (local $c0.x f32)
    (local $c0.y f32)
    (local $c0.z f32)
    (local $c1.x f32)
    (local $c1.y f32)
    (local $c1.z f32)
    (local $c2.x f32)
    (local $c2.y f32)
    (local $c2.z f32)
    (local f32 f32 f32 f32 f32 f32)
    local.get $right
    f32.load
    local.get $right
    f32.load offset=12
    local.get $right
    f32.load offset=24
    local.set $c0.z
    local.set $c0.y
    local.set $c0.x
    local.get $right
    f32.load offset=4
    local.get $right
    f32.load offset=16
    local.get $right
    f32.load offset=28
    local.set $c1.z
    local.set $c1.y
    local.set $c1.x
    local.get $right
    f32.load offset=8
    local.get $right
    f32.load offset=20
    local.get $right
    f32.load offset=32
    local.set $c2.z
    local.set $c2.y
    local.set $c2.x
    local.get $left
    f32.load
    local.get $left
    f32.load offset=4
    local.get $left
    f32.load offset=8
    local.set 14
    local.set 13
    local.set 12
    local.get 12
    local.get $c0.x
    f32.mul
    local.get 13
    local.get $c0.y
    f32.mul
    f32.add
    local.get 14
    local.get $c0.z
    f32.mul
    f32.add
    local.get $left
    f32.load
    local.get $left
    f32.load offset=4
    local.get $left
    f32.load offset=8
    local.set 14
    local.set 13
    local.set 12
    local.get 12
    local.get $c1.x
    f32.mul
    local.get 13
    local.get $c1.y
    f32.mul
    f32.add
    local.get 14
    local.get $c1.z
    f32.mul
    f32.add
    local.get $left
    f32.load
    local.get $left
    f32.load offset=4
    local.get $left
    f32.load offset=8
    local.set 14
    local.set 13
    local.set 12
    local.get 12
    local.get $c2.x
    f32.mul
    local.get 13
    local.get $c2.y
    f32.mul
    f32.add
    local.get 14
    local.get $c2.z
    f32.mul
    f32.add
    local.set 15
    local.set 16
    local.set 17
    local.get $out
    local.get 17
    f32.store
    local.get $out
    local.get 16
    f32.store offset=4
    local.get $out
    local.get 15
    f32.store offset=8
    local.get $left
    f32.load offset=12
    local.get $left
    f32.load offset=16
    local.get $left
    f32.load offset=20
    local.set 14
    local.set 13
    local.set 12
    local.get 12
    local.get $c0.x
    f32.mul
    local.get 13
    local.get $c0.y
    f32.mul
    f32.add
    local.get 14
    local.get $c0.z
    f32.mul
    f32.add
    local.get $left
    f32.load offset=12
    local.get $left
    f32.load offset=16
    local.get $left
    f32.load offset=20
    local.set 14
    local.set 13
    local.set 12
    local.get 12
    local.get $c1.x
    f32.mul
    local.get 13
    local.get $c1.y
    f32.mul
    f32.add
    local.get 14
    local.get $c1.z
    f32.mul
    f32.add
    local.get $left
    f32.load offset=12
    local.get $left
    f32.load offset=16
    local.get $left
    f32.load offset=20
    local.set 14
    local.set 13
    local.set 12
    local.get 12
    local.get $c2.x
    f32.mul
    local.get 13
    local.get $c2.y
    f32.mul
    f32.add
    local.get 14
    local.get $c2.z
    f32.mul
    f32.add
    local.set 15
    local.set 16
    local.set 17
    local.get $out
    local.get 17
    f32.store offset=12
    local.get $out
    local.get 16
    f32.store offset=16
    local.get $out
    local.get 15
    f32.store offset=20
    local.get $left
    f32.load offset=24
    local.get $left
    f32.load offset=28
    local.get $left
    f32.load offset=32
    local.set 14
    local.set 13
    local.set 12
    local.get 12
    local.get $c0.x
    f32.mul
    local.get 13
    local.get $c0.y
    f32.mul
    f32.add
    local.get 14
    local.get $c0.z
    f32.mul
    f32.add
    local.get $left
    f32.load offset=24
    local.get $left
    f32.load offset=28
    local.get $left
    f32.load offset=32
    local.set 14
    local.set 13
    local.set 12
    local.get 12
    local.get $c1.x
    f32.mul
    local.get 13
    local.get $c1.y
    f32.mul
    f32.add
    local.get 14
    local.get $c1.z
    f32.mul
    f32.add
    local.get $left
    f32.load offset=24
    local.get $left
    f32.load offset=28
    local.get $left
    f32.load offset=32
    local.set 14
    local.set 13
    local.set 12
    local.get 12
    local.get $c2.x
    f32.mul
    local.get 13
    local.get $c2.y
    f32.mul
    f32.add
    local.get 14
    local.get $c2.z
    f32.mul
    f32.add
    local.set 15
    local.set 16
    local.set 17
    local.get $out
    local.get 17
    f32.store offset=24
    local.get $out
    local.get 16
    f32.store offset=28
    local.get $out
    local.get 15
    f32.store offset=32
  )
  (func $quatMultiply (;2;) (type 2) (param $a.x f32) (param $a.y f32) (param $a.z f32) (param $a.w f32) (param $b.x f32) (param $b.y f32) (param $b.z f32) (param $b.w f32) (result f32 f32 f32 f32)
    local.get $a.w
    local.get $b.x
    f32.mul
    local.get $a.x
    local.get $b.w
    f32.mul
    f32.add
    local.get $a.y
    local.get $b.z
    f32.mul
    f32.add
    local.get $a.z
    local.get $b.y
    f32.mul
    f32.sub
    local.get $a.w
    local.get $b.y
    f32.mul
    local.get $a.x
    local.get $b.z
    f32.mul
    f32.sub
    local.get $a.y
    local.get $b.w
    f32.mul
    f32.add
    local.get $a.z
    local.get $b.x
    f32.mul
    f32.add
    local.get $a.w
    local.get $b.z
    f32.mul
    local.get $a.x
    local.get $b.y
    f32.mul
    f32.add
    local.get $a.y
    local.get $b.x
    f32.mul
    f32.sub
    local.get $a.z
    local.get $b.w
    f32.mul
    f32.add
    local.get $a.w
    local.get $b.w
    f32.mul
    local.get $a.x
    local.get $b.x
    f32.mul
    f32.sub
    local.get $a.y
    local.get $b.y
    f32.mul
    f32.sub
    local.get $a.z
    local.get $b.z
    f32.mul
    f32.sub
  )
  (func $rotate (;3;) (type 3) (param $q.x f32) (param $q.y f32) (param $q.z f32) (param $q.w f32) (param $v.x f32) (param $v.y f32) (param $v.z f32) (result f32 f32 f32)
    (local $u.x f32)
    (local $u.y f32)
    (local $u.z f32)
    (local $t.x f32)
    (local $t.y f32)
    (local $t.z f32)
    (local f32 f32 f32 f32 f32 f32 f32)
    local.get $q.x
    local.get $q.y
    local.get $q.z
    local.set $u.z
    local.set $u.y
    local.set $u.x
    local.get $u.y
    local.get $v.z
    f32.mul
    local.get $u.z
    local.get $v.y
    f32.mul
    f32.sub
    local.get $u.z
    local.get $v.x
    f32.mul
    local.get $u.x
    local.get $v.z
    f32.mul
    f32.sub
    local.get $u.x
    local.get $v.y
    f32.mul
    local.get $u.y
    local.get $v.x
    f32.mul
    f32.sub
    local.set 15
    local.set 14
    local.set 13
    f32.const 2
    local.set 16
    local.get 13
    local.get 16
    f32.mul
    local.get 14
    local.get 16
    f32.mul
    local.get 15
    local.get 16
    f32.mul
    local.set $t.z
    local.set $t.y
    local.set $t.x
    local.get $q.w
    local.set 16
    local.get $t.x
    local.get 16
    f32.mul
    local.get $t.y
    local.get 16
    f32.mul
    local.get $t.z
    local.get 16
    f32.mul
    local.set 15
    local.set 14
    local.set 13
    local.get $v.x
    local.get 13
    f32.add
    local.get $v.y
    local.get 14
    f32.add
    local.get $v.z
    local.get 15
    f32.add
    local.set 15
    local.set 14
    local.set 13
    local.get $u.y
    local.get $t.z
    f32.mul
    local.get $u.z
    local.get $t.y
    f32.mul
    f32.sub
    local.get $u.z
    local.get $t.x
    f32.mul
    local.get $u.x
    local.get $t.z
    f32.mul
    f32.sub
    local.get $u.x
    local.get $t.y
    f32.mul
    local.get $u.y
    local.get $t.x
    f32.mul
    f32.sub
    local.set 19
    local.set 18
    local.set 17
    local.get 13
    local.get 17
    f32.add
    local.get 14
    local.get 18
    f32.add
    local.get 15
    local.get 19
    f32.add
  )
  (func $setPoint (;4;) (type 4) (param $index i32) (param $x f32) (param $y f32) (param $z f32)
    (local i32 f32 f32 f32)
    local.get $index
    i32.const 12
    i32.mul
    local.set 4
    local.get $x
    local.get $y
    local.get $z
    local.set 5
    local.set 6
    local.set 7
    local.get 4
    local.get 7
    f32.store offset=65680
    local.get 4
    local.get 6
    f32.store offset=65684
    local.get 4
    local.get 5
    f32.store offset=65688
  )
  (func $setMatrixRow (;5;) (type 5) (param $matrix i32) (param $row i32) (param $x f32) (param $y f32) (param $z f32)
    (local $m i32)
    (local $value.x f32)
    (local $value.y f32)
    (local $value.z f32)
    local.get $matrix
    i32.const 36
    i32.mul
    i32.const 65536
    i32.add
    local.set $m
    local.get $x
    local.get $y
    local.get $z
    local.set $value.z
    local.set $value.y
    local.set $value.x
    local.get $row
    i32.eqz
    if
      local.get $m
      local.get $value.x
      f32.store
      local.get $m
      local.get $value.y
      f32.store offset=4
      local.get $m
      local.get $value.z
      f32.store offset=8
    else
      local.get $row
      i32.const 1
      i32.eq
      if
        local.get $m
        local.get $value.x
        f32.store offset=12
        local.get $m
        local.get $value.y
        f32.store offset=16
        local.get $m
        local.get $value.z
        f32.store offset=20
      else
        local.get $m
        local.get $value.x
        f32.store offset=24
        local.get $m
        local.get $value.y
        f32.store offset=28
        local.get $m
        local.get $value.z
        f32.store offset=32
      end
    end
  )
  (func $setOrientation (;6;) (type 6) (param $x f32) (param $y f32) (param $z f32) (param $w f32)
    (local f32 f32 f32 f32)
    local.get $x
    local.get $y
    local.get $z
    local.get $w
    local.set 4
    local.set 5
    local.set 6
    local.set 7
    i32.const 66448
    local.get 7
    f32.store
    i32.const 66448
    local.get 6
    f32.store offset=4
    i32.const 66448
    local.get 5
    f32.store offset=8
    i32.const 66448
    local.get 4
    f32.store offset=12
  )
  (func $spin (;7;) (type 6) (param $x f32) (param $y f32) (param $z f32) (param $w f32)
    (local f32 f32 f32 f32)
    i32.const 66448
    f32.load
    i32.const 66448
    f32.load offset=4
    i32.const 66448
    f32.load offset=8
    i32.const 66448
    f32.load offset=12
    local.get $x
    local.get $y
    local.get $z
    local.get $w
    call $quatMultiply
    local.set 4
    local.set 5
    local.set 6
    local.set 7
    i32.const 66448
    local.get 7
    f32.store
    i32.const 66448
    local.get 6
    f32.store offset=4
    i32.const 66448
    local.get 5
    f32.store offset=8
    i32.const 66448
    local.get 4
    f32.store offset=12
  )
  (func $combine (;8;) (type 7)
    i32.const 65608
    i32.const 65536
    i32.const 65572
    call $multiply
  )
  (func $run (;9;) (type 8) (param $count i32) (param $t f32) (result f32)
    (local $total f32)
    (local $index i32)
    (local $p.x f32)
    (local $p.y f32)
    (local $p.z f32)
    (local i32)
    (local $q.x f32)
    (local $q.y f32)
    (local $q.z f32)
    (local $mixed.x f32)
    (local $mixed.y f32)
    (local $mixed.z f32)
    (local f32 f32 f32)
    (local $n.x f32)
    (local $n.y f32)
    (local $n.z f32)
    (local f32 f32 f32 f32 f32)
    (local $r.x f32)
    (local $r.y f32)
    (local $r.z f32)
    f32.const 0
    local.set $total
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        i32.const 1
        i32.add
        local.get $count
        i32.ge_u
        br_if 1
        i32.const 65608
        local.get $index
        i32.const 12
        i32.mul
        local.tee 7
        f32.load offset=65680
        local.get 7
        f32.load offset=65684
        local.get 7
        f32.load offset=65688
        call $transform
        local.set $p.z
        local.set $p.y
        local.set $p.x
        i32.const 66448
        f32.load
        i32.const 66448
        f32.load offset=4
        i32.const 66448
        f32.load offset=8
        i32.const 66448
        f32.load offset=12
        local.get $index
        i32.const 1
        i32.add
        i32.const 12
        i32.mul
        local.tee 7
        f32.load offset=65680
        local.get 7
        f32.load offset=65684
        local.get 7
        f32.load offset=65688
        call $rotate
        local.set $q.z
        local.set $q.y
        local.set $q.x
        local.get $q.x
        local.get $p.x
        f32.sub
        local.get $q.y
        local.get $p.y
        f32.sub
        local.get $q.z
        local.get $p.z
        f32.sub
        local.set 16
        local.set 15
        local.set 14
        local.get 14
        local.get $t
        f32.mul
        local.get 15
        local.get $t
        f32.mul
        local.get 16
        local.get $t
        f32.mul
        local.set 16
        local.set 15
        local.set 14
        local.get $p.x
        local.get 14
        f32.add
        local.get $p.y
        local.get 15
        f32.add
        local.get $p.z
        local.get 16
        f32.add
        local.set $mixed.z
        local.set $mixed.y
        local.set $mixed.x
        local.get $p.y
        local.get $q.z
        f32.mul
        local.get $p.z
        local.get $q.y
        f32.mul
        f32.sub
        local.get $p.z
        local.get $q.x
        f32.mul
        local.get $p.x
        local.get $q.z
        f32.mul
        f32.sub
        local.get $p.x
        local.get $q.y
        f32.mul
        local.get $p.y
        local.get $q.x
        f32.mul
        f32.sub
        local.set 16
        local.set 15
        local.set 14
        block
          local.get 14
          local.get 14
          f32.mul
          local.get 15
          local.get 15
          f32.mul
          f32.add
          local.get 16
          local.get 16
          f32.mul
          f32.add
          f32.sqrt
          local.set 23
          local.get 23
          f32.const 0
          f32.eq
          if
            local.get 14
            local.get 15
            local.get 16
            local.set 22
            local.set 21
            local.set 20
            br 1
          end
          f32.const 1
          local.get 23
          f32.div
          local.set 24
          local.get 14
          local.get 24
          f32.mul
          local.get 15
          local.get 24
          f32.mul
          local.get 16
          local.get 24
          f32.mul
          local.set 22
          local.set 21
          local.set 20
        end
        local.get 20
        local.get 21
        local.get 22
        local.set $n.z
        local.set $n.y
        local.set $n.x
        f32.const 2
        local.get $mixed.x
        local.get $n.x
        f32.mul
        local.get $mixed.y
        local.get $n.y
        f32.mul
        f32.add
        local.get $mixed.z
        local.get $n.z
        f32.mul
        f32.add
        f32.mul
        local.set 23
        local.get $n.x
        local.get 23
        f32.mul
        local.get $n.y
        local.get 23
        f32.mul
        local.get $n.z
        local.get 23
        f32.mul
        local.set 16
        local.set 15
        local.set 14
        local.get $mixed.x
        local.get 14
        f32.sub
        local.get $mixed.y
        local.get 15
        f32.sub
        local.get $mixed.z
        local.get 16
        f32.sub
        local.set $r.z
        local.set $r.y
        local.set $r.x
        local.get $index
        i32.const 12
        i32.mul
        local.set 7
        local.get 7
        local.get $r.x
        f32.store offset=65680
        local.get 7
        local.get $r.y
        f32.store offset=65684
        local.get 7
        local.get $r.z
        f32.store offset=65688
        local.get $total
        local.get $r.x
        local.get $r.x
        f32.mul
        local.get $r.y
        local.get $r.y
        f32.mul
        f32.add
        local.get $r.z
        local.get $r.z
        f32.mul
        f32.add
        f32.sqrt
        local.get $n.x
        local.get $mixed.x
        f32.mul
        local.get $n.y
        local.get $mixed.y
        f32.mul
        f32.add
        local.get $n.z
        local.get $mixed.z
        f32.mul
        f32.add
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
  (func $pointX (;10;) (type 9) (param $index i32) (result f32)
    local.get $index
    i32.const 12
    i32.mul
    f32.load offset=65680
  )
  (func $pointY (;11;) (type 9) (param $index i32) (result f32)
    local.get $index
    i32.const 12
    i32.mul
    f32.load offset=65684
  )
  (func $pointZ (;12;) (type 9) (param $index i32) (result f32)
    local.get $index
    i32.const 12
    i32.mul
    f32.load offset=65688
  )
  (memory $memory (;0;) 2)
  (export "memory" (memory $memory))
  (export "setPoint" (func $setPoint))
  (export "setMatrixRow" (func $setMatrixRow))
  (export "setOrientation" (func $setOrientation))
  (export "spin" (func $spin))
  (export "combine" (func $combine))
  (export "run" (func $run))
  (export "pointX" (func $pointX))
  (export "pointY" (func $pointY))
  (export "pointZ" (func $pointZ))
)
