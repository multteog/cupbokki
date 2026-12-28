(module
  (type (;0;) (func (param i32 i32) (result i32)))
  (type (;1;) (func))
  (func $allocate (;0;) (type 0) (param $byteCount i32) (param $alignment i32) (result i32)
    local.get $byteCount
    local.get $alignment
    call $heap.allocate
  )
  (func $reset (;1;) (type 1)
    i32.const 65536
    global.set $heap.next
  )
  (func $heap.allocate (;2;) (type 0) (param $byteCount i32) (param $alignment i32) (result i32)
    (local $mask i32)
    (local $start i64)
    (local $end i64)
    (local $available i64)
    (local $missingPages i64)
    local.get $alignment
    i32.popcnt
    i32.const 1
    i32.ne
    if
      i32.const 0
      return
    end
    global.get $heap.next
    i32.eqz
    if
      i32.const 65536
      global.set $heap.next
    end
    local.get $alignment
    i32.const 1
    i32.sub
    local.set $mask
    global.get $heap.next
    i64.extend_i32_u
    local.get $mask
    i64.extend_i32_u
    i64.add
    local.get $mask
    i64.extend_i32_u
    i64.const -1
    i64.xor
    i64.and
    local.set $start
    local.get $start
    local.get $byteCount
    i64.extend_i32_u
    i64.add
    local.set $end
    local.get $end
    i64.const 4294967296
    i64.ge_u
    if
      i32.const 0
      return
    end
    memory.size
    i64.extend_i32_u
    i64.const 16
    i64.shl
    local.set $available
    local.get $end
    local.get $available
    i64.gt_u
    if
      local.get $end
      local.get $available
      i64.sub
      i64.const 65536
      i64.add
      i64.const 1
      i64.sub
      i64.const 16
      i64.shr_u
      local.set $missingPages
      local.get $missingPages
      i32.wrap_i64
      memory.grow
      i32.const 0
      i32.lt_s
      if
        i32.const 0
        return
      end
    end
    local.get $end
    i32.wrap_i64
    global.set $heap.next
    local.get $start
    i32.wrap_i64
  )
  (memory $memory (;0;) 1)
  (global $heap.next (;0;) (mut i32) (i32.const 0))
  (export "memory" (memory $memory))
  (export "allocate" (func $allocate))
  (export "reset" (func $reset))
)
