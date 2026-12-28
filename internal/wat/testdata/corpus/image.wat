(module
  (type (;0;) (func (param i32 i32)))
  (type (;1;) (func (param i32 i32 i32 i32)))
  (type (;2;) (func (param i32 i32 i32 i32 i32 i32)))
  (type (;3;) (func (param f32)))
  (type (;4;) (func (param i32 i32 i32)))
  (type (;5;) (func (result i32)))
  (func $grayscale (;0;) (type 0) (param $pixels.address i32) (param $pixels.length i32)
    (local $index i32)
    (local $r i32)
    (local $g i32)
    (local $b i32)
    (local $luma i32)
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        i32.const 4
        i32.add
        local.get $pixels.length
        i32.gt_u
        br_if 1
        local.get $index
        local.get $pixels.address
        i32.add
        i32.load8_u
        local.set $r
        local.get $index
        i32.const 1
        i32.add
        local.get $pixels.address
        i32.add
        i32.load8_u
        local.set $g
        local.get $index
        i32.const 2
        i32.add
        local.get $pixels.address
        i32.add
        i32.load8_u
        local.set $b
        local.get $r
        i32.const 77
        i32.mul
        local.get $g
        i32.const 150
        i32.mul
        i32.add
        local.get $b
        i32.const 29
        i32.mul
        i32.add
        i32.const 8
        i32.shr_u
        local.set $luma
        local.get $index
        local.get $pixels.address
        i32.add
        local.get $luma
        i32.store8
        local.get $index
        i32.const 1
        i32.add
        local.get $pixels.address
        i32.add
        local.get $luma
        i32.store8
        local.get $index
        i32.const 2
        i32.add
        local.get $pixels.address
        i32.add
        local.get $luma
        i32.store8
        local.get $index
        i32.const 4
        i32.add
        local.set $index
        br 0
      end
    end
  )
  (func $brightnessContrast (;1;) (type 1) (param $pixels.address i32) (param $pixels.length i32) (param $brightness i32) (param $contrast i32)
    (local $factor i32)
    (local $index i32)
    (local $value i32)
    i32.const 259
    local.get $contrast
    i32.const 255
    i32.add
    i32.mul
    i32.const 255
    i32.const 259
    local.get $contrast
    i32.sub
    i32.mul
    i32.const 256
    i32.div_s
    i32.const 1
    i32.add
    i32.div_s
    local.set $factor
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        local.get $pixels.length
        i32.ge_u
        br_if 1
        local.get $index
        i32.const 3
        i32.and
        i32.const 3
        i32.ne
        if
          local.get $index
          local.get $pixels.address
          i32.add
          i32.load8_u
          local.set $value
          local.get $factor
          local.get $value
          i32.const 128
          i32.sub
          i32.mul
          i32.const 8
          i32.shr_s
          i32.const 128
          i32.add
          local.get $brightness
          i32.add
          local.set $value
          local.get $index
          local.get $pixels.address
          i32.add
          block (result i32)
            local.get $value
            i32.const 0
            i32.lt_s
            if
              i32.const 0
              br 1
            end
            local.get $value
            i32.const 255
            i32.gt_s
            if
              i32.const 255
              br 1
            end
            local.get $value
          end
          i32.store8
        end
        local.get $index
        i32.const 1
        i32.add
        local.set $index
        br 0
      end
    end
  )
  (func $invert (;2;) (type 0) (param $pixels.address i32) (param $pixels.length i32)
    (local $index i32)
    (local $mask v128)
    (local $v v128)
    i32.const 0
    local.set $index
    v128.const i32x4 0x00ffffff 0x00ffffff 0x00ffffff 0x00ffffff
    local.set $mask
    block
      loop
        local.get $index
        i32.const 16
        i32.add
        local.get $pixels.length
        i32.gt_u
        br_if 1
        local.get $pixels.address
        local.get $index
        i32.add
        v128.load align=1
        local.set $v
        local.get $pixels.address
        local.get $index
        i32.add
        local.get $v
        local.get $mask
        v128.xor
        v128.store align=1
        local.get $index
        i32.const 16
        i32.add
        local.set $index
        br 0
      end
    end
    block
      loop
        local.get $index
        local.get $pixels.length
        i32.ge_u
        br_if 1
        local.get $index
        i32.const 3
        i32.and
        i32.const 3
        i32.ne
        if
          local.get $index
          local.get $pixels.address
          i32.add
          i32.const 255
          local.get $index
          local.get $pixels.address
          i32.add
          i32.load8_u
          i32.sub
          i32.store8
        end
        local.get $index
        i32.const 1
        i32.add
        local.set $index
        br 0
      end
    end
  )
  (func $blur (;3;) (type 2) (param $source.address i32) (param $source.length i32) (param $target.address i32) (param $target.length i32) (param $width i32) (param $height i32)
    (local $y i32)
    (local $x i32)
    (local $channel i32)
    (local $sum i32)
    (local $ky i32)
    (local $kx i32)
    (local $at i32)
    (local i32)
    i32.const 1
    local.set $y
    block
      loop
        local.get $y
        i32.const 1
        i32.add
        local.get $height
        i32.ge_u
        br_if 1
        i32.const 1
        local.set $x
        block
          loop
            local.get $x
            i32.const 1
            i32.add
            local.get $width
            i32.ge_u
            br_if 1
            i32.const 0
            local.set $channel
            block
              loop
                local.get $channel
                i32.const 3
                i32.ge_u
                br_if 1
                i32.const 0
                local.set $sum
                i32.const 0
                local.set $ky
                block
                  loop
                    local.get $ky
                    i32.const 3
                    i32.ge_u
                    br_if 1
                    i32.const 0
                    local.set $kx
                    block
                      loop
                        local.get $kx
                        i32.const 3
                        i32.ge_u
                        br_if 1
                        local.get $y
                        local.get $ky
                        i32.add
                        i32.const 1
                        i32.sub
                        local.get $width
                        i32.mul
                        local.get $x
                        local.get $kx
                        i32.add
                        i32.const 1
                        i32.sub
                        i32.add
                        i32.const 4
                        i32.mul
                        local.get $channel
                        i32.add
                        local.set $at
                        local.get $sum
                        local.get $at
                        local.get $source.address
                        i32.add
                        i32.load8_u
                        local.get $ky
                        i32.const 3
                        i32.mul
                        local.get $kx
                        i32.add
                        i32.const 2
                        i32.shl
                        i32.load offset=65792
                        i32.mul
                        i32.add
                        local.set $sum
                        local.get $kx
                        i32.const 1
                        i32.add
                        local.set $kx
                        br 0
                      end
                    end
                    local.get $ky
                    i32.const 1
                    i32.add
                    local.set $ky
                    br 0
                  end
                end
                local.get $y
                local.get $width
                i32.mul
                local.get $x
                i32.add
                i32.const 4
                i32.mul
                local.get $channel
                i32.add
                local.get $target.address
                i32.add
                local.get $sum
                i32.const 4
                i32.shr_s
                local.set 13
                block (result i32)
                  local.get 13
                  i32.const 0
                  i32.lt_s
                  if
                    i32.const 0
                    br 1
                  end
                  local.get 13
                  i32.const 255
                  i32.gt_s
                  if
                    i32.const 255
                    br 1
                  end
                  local.get 13
                end
                i32.store8
                local.get $channel
                i32.const 1
                i32.add
                local.set $channel
                br 0
              end
            end
            local.get $y
            local.get $width
            i32.mul
            local.get $x
            i32.add
            i32.const 4
            i32.mul
            i32.const 3
            i32.add
            local.get $target.address
            i32.add
            local.get $y
            local.get $width
            i32.mul
            local.get $x
            i32.add
            i32.const 4
            i32.mul
            i32.const 3
            i32.add
            local.get $source.address
            i32.add
            i32.load8_u
            i32.store8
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
  (func $buildGamma (;4;) (type 3) (param $exponentScale f32)
    (local $index i32)
    (local $unit f32)
    (local $curved f32)
    (local i32)
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        i32.const 256
        i32.ge_u
        br_if 1
        local.get $index
        f32.convert_i32_u
        f32.const 255
        f32.div
        local.set $unit
        local.get $unit
        f32.const 1
        local.get $exponentScale
        local.get $unit
        f32.const 1
        f32.sub
        f32.mul
        f32.add
        f32.mul
        local.set $curved
        local.get $index
        local.get $curved
        f32.const 255
        f32.mul
        f32.const 0.5
        f32.add
        i32.trunc_sat_f32_s
        local.set 4
        block (result i32)
          local.get 4
          i32.const 0
          i32.lt_s
          if
            i32.const 0
            br 1
          end
          local.get 4
          i32.const 255
          i32.gt_s
          if
            i32.const 255
            br 1
          end
          local.get 4
        end
        i32.store8 offset=65536
        local.get $index
        i32.const 1
        i32.add
        local.set $index
        br 0
      end
    end
  )
  (func $applyGamma (;5;) (type 0) (param $pixels.address i32) (param $pixels.length i32)
    (local $index i32)
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        i32.const 4
        i32.add
        local.get $pixels.length
        i32.gt_u
        br_if 1
        local.get $index
        local.get $pixels.address
        i32.add
        local.get $index
        local.get $pixels.address
        i32.add
        i32.load8_u
        i32.load8_u offset=65536
        i32.store8
        local.get $index
        i32.const 1
        i32.add
        local.get $pixels.address
        i32.add
        local.get $index
        i32.const 1
        i32.add
        local.get $pixels.address
        i32.add
        i32.load8_u
        i32.load8_u offset=65536
        i32.store8
        local.get $index
        i32.const 2
        i32.add
        local.get $pixels.address
        i32.add
        local.get $index
        i32.const 2
        i32.add
        local.get $pixels.address
        i32.add
        i32.load8_u
        i32.load8_u offset=65536
        i32.store8
        local.get $index
        i32.const 4
        i32.add
        local.set $index
        br 0
      end
    end
  )
  (func $threshold (;6;) (type 4) (param $pixels.address i32) (param $pixels.length i32) (param $level i32)
    (local $index i32)
    (local $luma i32)
    (local $out i32)
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        i32.const 4
        i32.add
        local.get $pixels.length
        i32.gt_u
        br_if 1
        local.get $index
        local.get $pixels.address
        i32.add
        i32.load8_u
        local.get $index
        i32.const 1
        i32.add
        local.get $pixels.address
        i32.add
        i32.load8_u
        i32.add
        local.get $index
        i32.const 2
        i32.add
        local.get $pixels.address
        i32.add
        i32.load8_u
        i32.add
        i32.const 3
        i32.div_u
        local.set $luma
        i32.const 0
        local.set $out
        local.get $luma
        local.get $level
        i32.ge_u
        if
          i32.const 255
          local.set $out
        end
        local.get $index
        local.get $pixels.address
        i32.add
        local.get $out
        i32.store8
        local.get $index
        i32.const 1
        i32.add
        local.get $pixels.address
        i32.add
        local.get $out
        i32.store8
        local.get $index
        i32.const 2
        i32.add
        local.get $pixels.address
        i32.add
        local.get $out
        i32.store8
        local.get $index
        i32.const 4
        i32.add
        local.set $index
        br 0
      end
    end
  )
  (func $alphaBlend (;7;) (type 1) (param $bottom.address i32) (param $bottom.length i32) (param $top.address i32) (param $top.length i32)
    (local $index i32)
    (local $alpha i32)
    (local $inverse i32)
    (local $c i32)
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        i32.const 4
        i32.add
        local.get $bottom.length
        i32.le_u
        if (result i32)
          local.get $index
          i32.const 4
          i32.add
          local.get $top.length
          i32.le_u
        else
          i32.const 0
        end
        i32.eqz
        br_if 1
        local.get $index
        i32.const 3
        i32.add
        local.get $top.address
        i32.add
        i32.load8_u
        local.set $alpha
        i32.const 255
        local.get $alpha
        i32.sub
        local.set $inverse
        i32.const 0
        local.set $c
        block
          loop
            local.get $c
            i32.const 3
            i32.ge_u
            br_if 1
            local.get $index
            local.get $c
            i32.add
            local.get $bottom.address
            i32.add
            local.get $index
            local.get $c
            i32.add
            local.get $top.address
            i32.add
            i32.load8_u
            local.get $alpha
            i32.mul
            local.get $index
            local.get $c
            i32.add
            local.get $bottom.address
            i32.add
            i32.load8_u
            local.get $inverse
            i32.mul
            i32.add
            i32.const 127
            i32.add
            i32.const 255
            i32.div_u
            i32.store8
            local.get $c
            i32.const 1
            i32.add
            local.set $c
            br 0
          end
        end
        local.get $index
        i32.const 4
        i32.add
        local.set $index
        br 0
      end
    end
  )
  (func $buffer (;8;) (type 5) (result i32)
    i32.const 65840
  )
  (memory $memory (;0;) 2)
  (export "memory" (memory $memory))
  (export "grayscale" (func $grayscale))
  (export "brightnessContrast" (func $brightnessContrast))
  (export "invert" (func $invert))
  (export "blur" (func $blur))
  (export "buildGamma" (func $buildGamma))
  (export "applyGamma" (func $applyGamma))
  (export "threshold" (func $threshold))
  (export "alphaBlend" (func $alphaBlend))
  (export "buffer" (func $buffer))
  (data (;0;) (i32.const 65792) "\01\00\00\00\02\00\00\00\01\00\00\00\02\00\00\00\04\00\00\00\02\00\00\00\01\00\00\00\02\00\00\00\01")
)
