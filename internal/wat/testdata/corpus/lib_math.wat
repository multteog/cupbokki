(module
  (type (;0;) (func (param f32) (result f32)))
  (type (;1;) (func (param f32 f32) (result f32)))
  (type (;2;) (func (param f64) (result f64 i32)))
  (type (;3;) (func (param f64) (result f64)))
  (func $sin (;0;) (type 0) (param $x f32) (result f32)
    local.get $x
    call $math.sin
  )
  (func $cos (;1;) (type 0) (param $x f32) (result f32)
    local.get $x
    call $math.cos
  )
  (func $tan (;2;) (type 0) (param $x f32) (result f32)
    local.get $x
    call $math.tan
  )
  (func $asin (;3;) (type 0) (param $x f32) (result f32)
    local.get $x
    call $math.asin
  )
  (func $acos (;4;) (type 0) (param $x f32) (result f32)
    local.get $x
    call $math.acos
  )
  (func $atan (;5;) (type 0) (param $x f32) (result f32)
    (local f64)
    local.get $x
    f64.promote_f32
    local.set 1
    local.get 1
    f64.abs
    call $math.arctangentOfMagnitude
    local.get 1
    f64.copysign
    f32.demote_f64
  )
  (func $atan2 (;6;) (type 1) (param $y f32) (param $x f32) (result f32)
    local.get $y
    local.get $x
    call $math.atan2
  )
  (func $exp (;7;) (type 0) (param $x f32) (result f32)
    local.get $x
    f64.promote_f32
    call $math.exponential
    f32.demote_f64
  )
  (func $log (;8;) (type 0) (param $x f32) (result f32)
    local.get $x
    call $math.log
  )
  (func $pow (;9;) (type 1) (param $x f32) (param $y f32) (result f32)
    local.get $x
    local.get $y
    call $math.pow
  )
  (func $math.reduceLarge (;10;) (type 2) (param $x f64) (result f64 i32)
    (local $bits i64)
    (local $significand i64)
    (local $firstDigit i32)
    (local $digits i32)
    (local $shift i64)
    (local $upper i64)
    (local $lower i64)
    (local $opposite i64)
    (local $partLow i64)
    (local $partHigh i64)
    (local $productLower i64)
    (local $productUpper i64)
    (local $fractionUpper i64)
    (local $fractionLower i64)
    (local $quadrant i32)
    (local $fraction f64)
    (local $remainder f64)
    local.get $x
    i64.reinterpret_f64
    i64.const 9223372036854775807
    i64.and
    local.set $bits
    local.get $bits
    i64.const 4503599627370495
    i64.and
    i64.const 4503599627370496
    i64.or
    i64.const 29
    i64.shr_u
    local.set $significand
    local.get $bits
    i64.const 52
    i64.shr_u
    i32.wrap_i64
    i32.const 984
    i32.sub
    local.set $firstDigit
    i32.const 65536
    local.get $firstDigit
    i32.const 6
    i32.shr_u
    i32.const 3
    i32.shl
    i32.add
    local.set $digits
    local.get $firstDigit
    i32.const 63
    i32.and
    i64.extend_i32_u
    local.set $shift
    local.get $digits
    i64.load
    local.set $upper
    local.get $digits
    i64.load offset=8
    local.set $lower
    local.get $shift
    i64.const 0
    i64.ne
    if
      i64.const 64
      local.get $shift
      i64.sub
      local.set $opposite
      local.get $upper
      local.get $shift
      i64.shl
      local.get $lower
      local.get $opposite
      i64.shr_u
      i64.or
      local.set $upper
      local.get $lower
      local.get $shift
      i64.shl
      local.get $digits
      i64.load offset=16
      local.get $opposite
      i64.shr_u
      i64.or
      local.set $lower
    end
    local.get $significand
    local.get $lower
    i64.const 4294967295
    i64.and
    i64.mul
    local.set $partLow
    local.get $significand
    local.get $lower
    i64.const 32
    i64.shr_u
    i64.mul
    local.set $partHigh
    local.get $partLow
    local.get $partHigh
    i64.const 32
    i64.shl
    i64.add
    local.set $productLower
    local.get $significand
    local.get $upper
    i64.mul
    local.get $partHigh
    i64.const 32
    i64.shr_u
    i64.add
    local.set $productUpper
    local.get $productLower
    local.get $partLow
    i64.lt_u
    if
      local.get $productUpper
      i64.const 1
      i64.add
      local.set $productUpper
    end
    local.get $productUpper
    i64.const 2
    i64.shl
    local.get $productLower
    i64.const 62
    i64.shr_u
    i64.or
    local.set $fractionUpper
    local.get $productLower
    i64.const 2
    i64.shl
    local.set $fractionLower
    local.get $productUpper
    i64.const 62
    i64.shr_u
    i32.wrap_i64
    local.get $fractionUpper
    i64.const 63
    i64.shr_u
    i32.wrap_i64
    i32.add
    local.set $quadrant
    local.get $fractionUpper
    f64.convert_i64_s
    local.get $fractionLower
    f64.convert_i64_u
    f64.const 5.421010862427522e-20
    f64.mul
    f64.add
    f64.const 5.421010862427522e-20
    f64.mul
    local.set $fraction
    local.get $fraction
    f64.const 1.5707963267948966
    f64.mul
    local.set $remainder
    local.get $x
    f64.const 0
    f64.lt
    if
      local.get $remainder
      f64.neg
      i32.const 0
      local.get $quadrant
      i32.sub
      return
    end
    local.get $remainder
    local.get $quadrant
  )
  (func $math.reduce (;11;) (type 2) (param $x f64) (result f64 i32)
    (local $count f64)
    local.get $x
    f64.abs
    f64.const 1.647099e+06
    f64.lt
    if
      local.get $x
      f64.const 0.6366197723675814
      f64.mul
      f64.nearest
      local.set $count
      local.get $x
      local.get $count
      f64.const 1.5707963267341256
      f64.mul
      f64.sub
      local.get $count
      f64.const 6.077100506506192e-11
      f64.mul
      f64.sub
      local.get $count
      i32.trunc_sat_f64_s
      return
    end
    local.get $x
    call $math.reduceLarge
  )
  (func $math.sineKernel (;12;) (type 3) (param $x f64) (result f64)
    (local $square f64)
    local.get $x
    local.get $x
    f64.mul
    local.set $square
    local.get $x
    f64.const 1
    local.get $square
    f64.const -0.16666666666663507
    local.get $square
    f64.const 0.008333333330837803
    local.get $square
    f64.const -0.00019841266685730635
    local.get $square
    f64.const 2.755592193050132e-06
    local.get $square
    f64.const -2.479933066161236e-08
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
  )
  (func $math.cosineKernel (;13;) (type 3) (param $x f64) (result f64)
    (local $square f64)
    local.get $x
    local.get $x
    f64.mul
    local.set $square
    f64.const 1
    local.get $square
    f64.const -0.49999999999959016
    local.get $square
    f64.const 0.041666666634282486
    local.get $square
    f64.const -0.0013888884792563401
    local.get $square
    f64.const 2.4799772932402087e-05
    local.get $square
    f64.const -2.7228978057892405e-07
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
  )
  (func $math.sin (;14;) (type 0) (param $x f32) (result f32)
    (local $wide f64)
    (local $magnitude f64)
    (local $reduced.remainder f64)
    (local $reduced.quadrant i32)
    (local $quadrant i32)
    (local $result f64)
    local.get $x
    f64.promote_f32
    local.set $wide
    local.get $wide
    f64.abs
    local.set $magnitude
    local.get $magnitude
    f64.const 0.7853981633974483
    f64.le
    if
      local.get $wide
      call $math.sineKernel
      f32.demote_f64
      return
    end
    local.get $magnitude
    f64.const 3.4028234663852886e+38
    f64.le
    i32.eqz
    if
      local.get $x
      local.get $x
      f32.sub
      return
    end
    local.get $wide
    call $math.reduce
    local.set $reduced.quadrant
    local.set $reduced.remainder
    local.get $reduced.quadrant
    i32.const 3
    i32.and
    local.set $quadrant
    f64.const 0
    local.set $result
    local.get $quadrant
    i32.const 1
    i32.and
    i32.eqz
    if
      local.get $reduced.remainder
      call $math.sineKernel
      local.set $result
    else
      local.get $reduced.remainder
      call $math.cosineKernel
      local.set $result
    end
    local.get $quadrant
    i32.const 2
    i32.ge_u
    if
      local.get $result
      f64.neg
      local.set $result
    end
    local.get $result
    f32.demote_f64
  )
  (func $math.cos (;15;) (type 0) (param $x f32) (result f32)
    (local $wide f64)
    (local $magnitude f64)
    (local $reduced.remainder f64)
    (local $reduced.quadrant i32)
    (local $quadrant i32)
    (local $result f64)
    local.get $x
    f64.promote_f32
    local.set $wide
    local.get $wide
    f64.abs
    local.set $magnitude
    local.get $magnitude
    f64.const 0.7853981633974483
    f64.le
    if
      local.get $wide
      call $math.cosineKernel
      f32.demote_f64
      return
    end
    local.get $magnitude
    f64.const 3.4028234663852886e+38
    f64.le
    i32.eqz
    if
      local.get $x
      local.get $x
      f32.sub
      return
    end
    local.get $wide
    call $math.reduce
    local.set $reduced.quadrant
    local.set $reduced.remainder
    local.get $reduced.quadrant
    i32.const 3
    i32.and
    local.set $quadrant
    f64.const 0
    local.set $result
    local.get $quadrant
    i32.const 1
    i32.and
    i32.eqz
    if
      local.get $reduced.remainder
      call $math.cosineKernel
      local.set $result
    else
      local.get $reduced.remainder
      call $math.sineKernel
      local.set $result
    end
    local.get $quadrant
    i32.const 1
    i32.eq
    if (result i32)
      i32.const 1
    else
      local.get $quadrant
      i32.const 2
      i32.eq
    end
    if
      local.get $result
      f64.neg
      local.set $result
    end
    local.get $result
    f32.demote_f64
  )
  (func $math.tan (;16;) (type 0) (param $x f32) (result f32)
    (local $wide f64)
    (local $magnitude f64)
    (local $reduced.remainder f64)
    (local $reduced.quadrant i32)
    local.get $x
    f64.promote_f32
    local.set $wide
    local.get $wide
    f64.abs
    local.set $magnitude
    local.get $magnitude
    f64.const 0.7853981633974483
    f64.le
    if
      local.get $wide
      call $math.sineKernel
      local.get $wide
      call $math.cosineKernel
      f64.div
      f32.demote_f64
      return
    end
    local.get $magnitude
    f64.const 3.4028234663852886e+38
    f64.le
    i32.eqz
    if
      local.get $x
      local.get $x
      f32.sub
      return
    end
    local.get $wide
    call $math.reduce
    local.set $reduced.quadrant
    local.set $reduced.remainder
    local.get $reduced.quadrant
    i32.const 1
    i32.and
    i32.eqz
    if
      local.get $reduced.remainder
      call $math.sineKernel
      local.get $reduced.remainder
      call $math.cosineKernel
      f64.div
      f32.demote_f64
      return
    end
    local.get $reduced.remainder
    call $math.cosineKernel
    f64.neg
    local.get $reduced.remainder
    call $math.sineKernel
    f64.div
    f32.demote_f64
  )
  (func $math.arcsineKernel (;17;) (type 3) (param $x f64) (result f64)
    (local $square f64)
    local.get $x
    local.get $x
    f64.mul
    local.set $square
    local.get $x
    f64.const 1
    local.get $square
    f64.const 0.16666666665495072
    local.get $square
    f64.const 0.07500000598830688
    local.get $square
    f64.const 0.044642358484621614
    local.get $square
    f64.const 0.03039763412658658
    local.get $square
    f64.const 0.022132443743544172
    local.get $square
    f64.const 0.019306259870973008
    local.get $square
    f64.const 0.0054431885946542025
    local.get $square
    f64.const 0.02930523524992168
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
  )
  (func $math.asin (;18;) (type 0) (param $x f32) (result f32)
    (local $wide f64)
    (local $magnitude f64)
    (local $result f64)
    local.get $x
    f64.promote_f32
    local.set $wide
    local.get $wide
    f64.abs
    local.set $magnitude
    local.get $magnitude
    f64.const 0.5
    f64.le
    if
      local.get $wide
      call $math.arcsineKernel
      f32.demote_f64
      return
    end
    local.get $magnitude
    f64.const 1
    f64.le
    i32.eqz
    if
      local.get $x
      local.get $x
      f32.sub
      local.get $x
      local.get $x
      f32.sub
      f32.div
      return
    end
    f64.const 1.5707963267948966
    f64.const 2
    f64.const 1
    local.get $magnitude
    f64.sub
    f64.const 0.5
    f64.mul
    f64.sqrt
    call $math.arcsineKernel
    f64.mul
    f64.sub
    local.set $result
    local.get $result
    local.get $wide
    f64.copysign
    f32.demote_f64
  )
  (func $math.acos (;19;) (type 0) (param $x f32) (result f32)
    (local $wide f64)
    (local $magnitude f64)
    (local $halfAngle f64)
    local.get $x
    f64.promote_f32
    local.set $wide
    local.get $wide
    f64.abs
    local.set $magnitude
    local.get $magnitude
    f64.const 0.5
    f64.le
    if
      f64.const 1.5707963267948966
      local.get $wide
      call $math.arcsineKernel
      f64.sub
      f32.demote_f64
      return
    end
    local.get $magnitude
    f64.const 1
    f64.le
    i32.eqz
    if
      local.get $x
      local.get $x
      f32.sub
      local.get $x
      local.get $x
      f32.sub
      f32.div
      return
    end
    f64.const 1
    local.get $magnitude
    f64.sub
    f64.const 0.5
    f64.mul
    f64.sqrt
    call $math.arcsineKernel
    local.set $halfAngle
    local.get $wide
    f64.const 0
    f64.lt
    if
      f64.const 3.141592653589793
      f64.const 2
      local.get $halfAngle
      f64.mul
      f64.sub
      f32.demote_f64
      return
    end
    f64.const 2
    local.get $halfAngle
    f64.mul
    f32.demote_f64
  )
  (func $math.arctangentOfMagnitude (;20;) (type 3) (param $magnitude f64) (result f64)
    (local $reference f64)
    (local $argument f64)
    (local $square f64)
    (local $series f64)
    f64.const 0
    local.set $reference
    local.get $magnitude
    local.set $argument
    local.get $magnitude
    f64.const 0.41421356237309503
    f64.gt
    if
      local.get $magnitude
      f64.const 2.414213562373095
      f64.lt
      if
        f64.const 0.7853981633974483
        local.set $reference
        local.get $magnitude
        f64.const 1
        f64.sub
        local.get $magnitude
        f64.const 1
        f64.add
        f64.div
        local.set $argument
      else
        f64.const 1.5707963267948966
        local.set $reference
        f64.const -1
        local.get $magnitude
        f64.div
        local.set $argument
      end
    end
    local.get $argument
    local.get $argument
    f64.mul
    local.set $square
    f64.const -0.3333333333143475
    local.get $square
    f64.const 0.1999999891439741
    local.get $square
    f64.const -0.14285612288525043
    local.get $square
    f64.const 0.11107488939626638
    local.get $square
    f64.const -0.0902890650193351
    local.get $square
    f64.const 0.07134888129300343
    local.get $square
    f64.const -0.040423018719291465
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    local.set $series
    local.get $reference
    local.get $argument
    f64.const 1
    local.get $square
    local.get $series
    f64.mul
    f64.add
    f64.mul
    f64.add
  )
  (func $math.atan2 (;21;) (type 1) (param $y f32) (param $x f32) (result f32)
    (local $wideY f64)
    (local $magnitudeX f64)
    (local $magnitudeY f64)
    (local $isNegativeX i32)
    (local $angle f64)
    local.get $x
    local.get $x
    f32.ne
    if (result i32)
      i32.const 1
    else
      local.get $y
      local.get $y
      f32.ne
    end
    if
      local.get $x
      local.get $y
      f32.add
      return
    end
    local.get $y
    f64.promote_f32
    local.set $wideY
    local.get $x
    f32.abs
    f64.promote_f32
    local.set $magnitudeX
    local.get $wideY
    f64.abs
    local.set $magnitudeY
    local.get $x
    i32.reinterpret_f32
    i32.const 31
    i32.shr_u
    i32.const 0
    i32.ne
    local.set $isNegativeX
    f64.const 0
    local.set $angle
    local.get $magnitudeX
    f64.const inf
    f64.eq
    if (result i32)
      local.get $magnitudeY
      f64.const inf
      f64.eq
    else
      i32.const 0
    end
    if
      f64.const 0.7853981633974483
      local.set $angle
    else
      local.get $magnitudeY
      f64.const 0
      f64.ne
      if
        local.get $magnitudeY
        local.get $magnitudeX
        f64.div
        call $math.arctangentOfMagnitude
        local.set $angle
      end
    end
    local.get $isNegativeX
    if
      f64.const 3.141592653589793
      local.get $angle
      f64.sub
      local.set $angle
    end
    local.get $angle
    local.get $wideY
    f64.copysign
    f32.demote_f64
  )
  (func $math.exponential (;22;) (type 3) (param $x f64) (result f64)
    (local $count f64)
    (local $remainder f64)
    (local $series f64)
    (local $result f64)
    local.get $x
    local.get $x
    f64.ne
    if
      local.get $x
      return
    end
    local.get $x
    f64.const 100
    f64.gt
    if
      f64.const inf
      return
    end
    local.get $x
    f64.const -120
    f64.lt
    if
      f64.const 0
      return
    end
    local.get $x
    f64.const 1.4426950408889634
    f64.mul
    f64.nearest
    local.set $count
    local.get $x
    local.get $count
    f64.const 0.6931471805599453
    f64.mul
    f64.sub
    local.set $remainder
    f64.const 0.5000000000000001
    local.get $remainder
    f64.const 0.16666666719088266
    local.get $remainder
    f64.const 0.04166666671906061
    local.get $remainder
    f64.const 0.008333298443461581
    local.get $remainder
    f64.const 0.001388885401072259
    local.get $remainder
    f64.const 0.000198993074972662
    local.get $remainder
    f64.const 2.4859611198430497e-05
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    local.set $series
    f64.const 1
    local.get $remainder
    local.get $remainder
    local.get $remainder
    f64.mul
    local.get $series
    f64.mul
    f64.add
    f64.add
    local.set $result
    local.get $result
    local.get $count
    i64.trunc_sat_f64_s
    i64.const 1023
    i64.add
    i64.const 52
    i64.shl
    f64.reinterpret_i64
    f64.mul
  )
  (func $math.logarithm (;23;) (type 3) (param $x f64) (result f64)
    (local $bits i64)
    (local $high i32)
    (local $exponent i32)
    (local $isUpperHalf i32)
    (local $significandBits i64)
    (local $offset f64)
    (local $ratio f64)
    (local $square f64)
    (local $series f64)
    local.get $x
    i64.reinterpret_f64
    local.set $bits
    local.get $bits
    i64.const 32
    i64.shr_u
    i32.wrap_i64
    local.set $high
    local.get $high
    i32.const 20
    i32.shr_s
    i32.const 1023
    i32.sub
    local.set $exponent
    local.get $high
    i32.const 1048575
    i32.and
    local.set $high
    local.get $high
    i32.const 614244
    i32.add
    i32.const 1048576
    i32.and
    local.set $isUpperHalf
    local.get $exponent
    local.get $isUpperHalf
    i32.const 20
    i32.shr_s
    i32.add
    local.set $exponent
    local.get $high
    local.get $isUpperHalf
    i32.const 1072693248
    i32.xor
    i32.or
    i64.extend_i32_u
    i64.const 32
    i64.shl
    local.get $bits
    i64.const 4294967295
    i64.and
    i64.or
    local.set $significandBits
    local.get $significandBits
    f64.reinterpret_i64
    f64.const 1
    f64.sub
    local.set $offset
    local.get $offset
    f64.const 2
    local.get $offset
    f64.add
    f64.div
    local.set $ratio
    local.get $ratio
    local.get $ratio
    f64.mul
    local.set $square
    f64.const 0.6666666666666204
    local.get $square
    f64.const 0.40000000011235815
    local.get $square
    f64.const 0.2857142412792705
    local.get $square
    f64.const 0.22222863542668464
    local.get $square
    f64.const 0.1814013448964876
    local.get $square
    f64.const 0.1662275906982554
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    local.set $series
    local.get $exponent
    f64.convert_i32_s
    f64.const 0.6931471805599453
    f64.mul
    local.get $ratio
    f64.const 2
    local.get $square
    local.get $series
    f64.mul
    f64.add
    f64.mul
    f64.add
  )
  (func $math.log (;24;) (type 0) (param $x f32) (result f32)
    local.get $x
    f32.const 0
    f32.gt
    if (result i32)
      local.get $x
      f32.const inf
      f32.lt
    else
      i32.const 0
    end
    if
      local.get $x
      f64.promote_f32
      call $math.logarithm
      f32.demote_f64
      return
    end
    local.get $x
    f32.const 0
    f32.eq
    if
      f32.const -inf
      return
    end
    local.get $x
    f32.const 0
    f32.lt
    if
      local.get $x
      local.get $x
      f32.sub
      local.get $x
      local.get $x
      f32.sub
      f32.div
      return
    end
    local.get $x
  )
  (func $math.pow (;25;) (type 1) (param $x f32) (param $y f32) (result f32)
    (local $wideY f64)
    (local $magnitude f64)
    (local $magnitudeY f64)
    (local $isNegativeX i32)
    (local $isNegativeY i32)
    (local $isOddInteger i32)
    (local $isInteger i32)
    (local $sign f64)
    local.get $y
    f32.const 0
    f32.eq
    if (result i32)
      i32.const 1
    else
      local.get $x
      f32.const 1
      f32.eq
    end
    if
      f32.const 1
      return
    end
    local.get $x
    local.get $x
    f32.ne
    if (result i32)
      i32.const 1
    else
      local.get $y
      local.get $y
      f32.ne
    end
    if
      local.get $x
      local.get $y
      f32.add
      return
    end
    local.get $y
    f64.promote_f32
    local.set $wideY
    local.get $x
    f32.abs
    f64.promote_f32
    local.set $magnitude
    local.get $wideY
    f64.abs
    local.set $magnitudeY
    local.get $x
    i32.reinterpret_f32
    i32.const 31
    i32.shr_u
    i32.const 0
    i32.ne
    local.set $isNegativeX
    local.get $wideY
    f64.const 0
    f64.lt
    local.set $isNegativeY
    i32.const 0
    local.set $isOddInteger
    local.get $magnitudeY
    f64.const 1.6777216e+07
    f64.ge
    local.set $isInteger
    local.get $isInteger
    i32.eqz
    if (result i32)
      local.get $wideY
      f64.trunc
      local.get $wideY
      f64.eq
    else
      i32.const 0
    end
    if
      i32.const 1
      local.set $isInteger
      local.get $magnitudeY
      i32.trunc_sat_f64_s
      i32.const 1
      i32.and
      local.set $isOddInteger
    end
    local.get $magnitudeY
    f64.const inf
    f64.eq
    if
      local.get $magnitude
      f64.const 1
      f64.eq
      if
        f32.const 1
        return
      end
      local.get $magnitude
      f64.const 1
      f64.gt
      local.get $isNegativeY
      i32.ne
      if
        f32.const inf
        return
      end
      f32.const 0
      return
    end
    local.get $magnitudeY
    f64.const 1
    f64.eq
    if
      local.get $isNegativeY
      if
        f32.const 1
        local.get $x
        f32.div
        return
      end
      local.get $x
      return
    end
    f64.const 1
    local.set $sign
    local.get $isNegativeX
    if (result i32)
      local.get $isOddInteger
    else
      i32.const 0
    end
    if
      f64.const -1
      local.set $sign
    end
    local.get $magnitude
    f64.const inf
    f64.eq
    if (result i32)
      i32.const 1
    else
      local.get $magnitude
      f64.const 0
      f64.eq
    end
    if
      local.get $isNegativeY
      if
        local.get $sign
        local.get $magnitude
        f64.div
        f32.demote_f64
        return
      end
      local.get $sign
      local.get $magnitude
      f64.mul
      f32.demote_f64
      return
    end
    local.get $isNegativeX
    if (result i32)
      local.get $isInteger
      i32.eqz
    else
      i32.const 0
    end
    if
      local.get $x
      local.get $x
      f32.sub
      local.get $x
      local.get $x
      f32.sub
      f32.div
      return
    end
    local.get $wideY
    f64.const 2
    f64.eq
    if
      local.get $x
      local.get $x
      f32.mul
      return
    end
    local.get $wideY
    f64.const 0.5
    f64.eq
    if
      local.get $x
      f32.sqrt
      return
    end
    local.get $sign
    local.get $wideY
    local.get $magnitude
    call $math.logarithm
    f64.mul
    call $math.exponential
    f64.mul
    f32.demote_f64
  )
  (memory $memory (;0;) 2)
  (export "memory" (memory $memory))
  (export "sin" (func $sin))
  (export "cos" (func $cos))
  (export "tan" (func $tan))
  (export "asin" (func $asin))
  (export "acos" (func $acos))
  (export "atan" (func $atan))
  (export "atan2" (func $atan2))
  (export "exp" (func $exp))
  (export "log" (func $log))
  (export "pow" (func $pow))
  (data (;0;) (i32.const 65544) ")\15DNn\83\f9\a2\c0\dd4\f5\d1W'\fcA\90C<\99\95b\dba\c5\bb\de\abcQ\fe")
)
