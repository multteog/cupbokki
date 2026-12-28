(module
  (type (;0;) (func (result i32)))
  (func $one (;0;) (type 0) (result i32)
    i32.const 1
  )
  (memory $memory (;0;) 1)
  (export "memory" (memory $memory))
  (export "one" (func $one))
)
