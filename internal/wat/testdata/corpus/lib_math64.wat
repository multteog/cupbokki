(module
  (type (;0;) (func (param f64) (result f64)))
  (type (;1;) (func (param f64 f64) (result f64)))
  (type (;2;) (func (param f64 i32) (result f64)))
  (type (;3;) (func (param i64 i64) (result i64)))
  (type (;4;) (func (param f64) (result f64 f64 i32)))
  (type (;5;) (func (param f64 f64 i32) (result f64)))
  (type (;6;) (func (param f64) (result f64 f64)))
  (type (;7;) (func (param f64 f64 f64 f64) (result f64)))
  (func $sin (;0;) (type 0) (param $x f64) (result f64)
    local.get $x
    call $math64.sin
  )
  (func $cos (;1;) (type 0) (param $x f64) (result f64)
    local.get $x
    call $math64.cos
  )
  (func $tan (;2;) (type 0) (param $x f64) (result f64)
    local.get $x
    call $math64.tan
  )
  (func $asin (;3;) (type 0) (param $x f64) (result f64)
    local.get $x
    call $math64.asin
  )
  (func $acos (;4;) (type 0) (param $x f64) (result f64)
    local.get $x
    call $math64.acos
  )
  (func $atan (;5;) (type 0) (param $x f64) (result f64)
    local.get $x
    call $math64.atan
  )
  (func $atan2 (;6;) (type 1) (param $y f64) (param $x f64) (result f64)
    local.get $y
    local.get $x
    call $math64.atan2
  )
  (func $exp (;7;) (type 0) (param $x f64) (result f64)
    local.get $x
    call $math64.exp
  )
  (func $log (;8;) (type 0) (param $x f64) (result f64)
    local.get $x
    call $math64.log
  )
  (func $pow (;9;) (type 1) (param $x f64) (param $y f64) (result f64)
    local.get $x
    local.get $y
    call $math64.pow
  )
  (func $math64.scaleByPowerOfTwo (;10;) (type 2) (param $value f64) (param $exponent i32) (result f64)
    local.get $exponent
    i32.const 1023
    i32.gt_s
    if
      local.get $value
      f64.const 8.98846567431158e+307
      f64.mul
      local.set $value
      local.get $exponent
      i32.const 1023
      i32.sub
      local.set $exponent
    else
      local.get $exponent
      i32.const -1022
      i32.lt_s
      if
        local.get $value
        f64.const 2.004168360008973e-292
        f64.mul
        local.set $value
        local.get $exponent
        i32.const 969
        i32.add
        local.set $exponent
      end
    end
    local.get $value
    local.get $exponent
    i32.const 1023
    i32.add
    i64.extend_i32_u
    i64.const 52
    i64.shl
    f64.reinterpret_i64
    f64.mul
  )
  (func $math64.multiplyHigh (;11;) (type 3) (param $left i64) (param $right i64) (result i64)
    (local $leftLow i64)
    (local $leftHigh i64)
    (local $rightLow i64)
    (local $rightHigh i64)
    (local $lowHigh i64)
    (local $highLow i64)
    (local $middle i64)
    local.get $left
    i64.const 4294967295
    i64.and
    local.set $leftLow
    local.get $left
    i64.const 32
    i64.shr_u
    local.set $leftHigh
    local.get $right
    i64.const 4294967295
    i64.and
    local.set $rightLow
    local.get $right
    i64.const 32
    i64.shr_u
    local.set $rightHigh
    local.get $leftLow
    local.get $rightHigh
    i64.mul
    local.set $lowHigh
    local.get $leftHigh
    local.get $rightLow
    i64.mul
    local.set $highLow
    local.get $leftLow
    local.get $rightLow
    i64.mul
    i64.const 32
    i64.shr_u
    local.get $lowHigh
    i64.const 4294967295
    i64.and
    i64.add
    local.get $highLow
    i64.const 4294967295
    i64.and
    i64.add
    local.set $middle
    local.get $leftHigh
    local.get $rightHigh
    i64.mul
    local.get $lowHigh
    i64.const 32
    i64.shr_u
    i64.add
    local.get $highLow
    i64.const 32
    i64.shr_u
    i64.add
    local.get $middle
    i64.const 32
    i64.shr_u
    i64.add
  )
  (func $math64.reduceMedium (;12;) (type 4) (param $x f64) (result f64 f64 i32)
    (local $count f64)
    (local $remainder f64)
    (local $tail f64)
    (local $high f64)
    (local $exponent i32)
    (local $previous f64)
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
    local.set $remainder
    local.get $count
    f64.const 6.077100506506192e-11
    f64.mul
    local.set $tail
    local.get $remainder
    local.get $tail
    f64.sub
    local.set $high
    local.get $x
    i64.reinterpret_f64
    i64.const 32
    i64.shr_u
    i32.wrap_i64
    i32.const 20
    i32.shr_s
    i32.const 2047
    i32.and
    local.set $exponent
    local.get $exponent
    local.get $high
    i64.reinterpret_f64
    i64.const 32
    i64.shr_u
    i32.wrap_i64
    i32.const 20
    i32.shr_s
    i32.const 2047
    i32.and
    i32.sub
    i32.const 16
    i32.gt_s
    if
      local.get $remainder
      local.set $previous
      local.get $count
      f64.const 6.077100506303966e-11
      f64.mul
      local.set $tail
      local.get $previous
      local.get $tail
      f64.sub
      local.set $remainder
      local.get $count
      f64.const 2.0222662487959506e-21
      f64.mul
      local.get $previous
      local.get $remainder
      f64.sub
      local.get $tail
      f64.sub
      f64.sub
      local.set $tail
      local.get $remainder
      local.get $tail
      f64.sub
      local.set $high
      local.get $exponent
      local.get $high
      i64.reinterpret_f64
      i64.const 32
      i64.shr_u
      i32.wrap_i64
      i32.const 20
      i32.shr_s
      i32.const 2047
      i32.and
      i32.sub
      i32.const 49
      i32.gt_s
      if
        local.get $remainder
        local.set $previous
        local.get $count
        f64.const 2.0222662487111665e-21
        f64.mul
        local.set $tail
        local.get $previous
        local.get $tail
        f64.sub
        local.set $remainder
        local.get $count
        f64.const 8.4784276603689e-32
        f64.mul
        local.get $previous
        local.get $remainder
        f64.sub
        local.get $tail
        f64.sub
        f64.sub
        local.set $tail
        local.get $remainder
        local.get $tail
        f64.sub
        local.set $high
      end
    end
    local.get $high
    local.get $remainder
    local.get $high
    f64.sub
    local.get $tail
    f64.sub
    local.get $count
    i32.trunc_sat_f64_s
  )
  (func $math64.reduceLarge (;13;) (type 4) (param $x f64) (result f64 f64 i32)
    (local $bits i64)
    (local $significand i64)
    (local $firstDigit i32)
    (local $digits i32)
    (local $shift i64)
    (local $upper i64)
    (local $middle i64)
    (local $lower i64)
    (local $opposite i64)
    (local $productLower i64)
    (local $productMiddle i64)
    (local $sumMiddle i64)
    (local $carry i64)
    (local $sumUpper i64)
    (local $quadrant i32)
    (local $fractionUpper i64)
    (local $fractionMiddle i64)
    (local $fractionLower i64)
    (local $isAboveHalf i32)
    (local $leadingZeros i64)
    (local $normalizing i64)
    (local $unit f64)
    (local $fraction f64)
    (local $fractionTail f64)
    (local $fractionUpperHalf f64)
    (local $fractionLowerHalf f64)
    (local $product f64)
    (local $productTail f64)
    (local $high f64)
    (local $low f64)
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
    local.set $significand
    local.get $bits
    i64.const 52
    i64.shr_u
    i32.wrap_i64
    i32.const 1013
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
    local.set $middle
    local.get $digits
    i64.load offset=16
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
      local.get $middle
      local.get $opposite
      i64.shr_u
      i64.or
      local.set $upper
      local.get $middle
      local.get $shift
      i64.shl
      local.get $lower
      local.get $opposite
      i64.shr_u
      i64.or
      local.set $middle
      local.get $lower
      local.get $shift
      i64.shl
      local.get $digits
      i64.load offset=24
      local.get $opposite
      i64.shr_u
      i64.or
      local.set $lower
    end
    local.get $significand
    local.get $lower
    i64.mul
    local.set $productLower
    local.get $significand
    local.get $middle
    i64.mul
    local.set $productMiddle
    local.get $productMiddle
    local.get $significand
    local.get $lower
    call $math64.multiplyHigh
    i64.add
    local.set $sumMiddle
    local.get $significand
    local.get $middle
    call $math64.multiplyHigh
    local.set $carry
    local.get $sumMiddle
    local.get $productMiddle
    i64.lt_u
    if
      local.get $carry
      i64.const 1
      i64.add
      local.set $carry
    end
    local.get $significand
    local.get $upper
    i64.mul
    local.get $carry
    i64.add
    local.set $sumUpper
    local.get $sumUpper
    i64.const 62
    i64.shr_u
    i32.wrap_i64
    local.set $quadrant
    local.get $sumUpper
    i64.const 2
    i64.shl
    local.get $sumMiddle
    i64.const 62
    i64.shr_u
    i64.or
    local.set $fractionUpper
    local.get $sumMiddle
    i64.const 2
    i64.shl
    local.get $productLower
    i64.const 62
    i64.shr_u
    i64.or
    local.set $fractionMiddle
    local.get $productLower
    i64.const 2
    i64.shl
    local.set $fractionLower
    local.get $fractionUpper
    i64.const 63
    i64.shr_u
    i64.const 0
    i64.ne
    local.set $isAboveHalf
    local.get $isAboveHalf
    if
      local.get $quadrant
      i32.const 1
      i32.add
      local.set $quadrant
      local.get $fractionUpper
      i64.const -1
      i64.xor
      local.set $fractionUpper
      local.get $fractionMiddle
      i64.const -1
      i64.xor
      local.set $fractionMiddle
      i64.const 0
      local.get $fractionLower
      i64.sub
      local.set $fractionLower
      local.get $fractionLower
      i64.eqz
      if
        local.get $fractionMiddle
        i64.const 1
        i64.add
        local.set $fractionMiddle
        local.get $fractionMiddle
        i64.eqz
        if
          local.get $fractionUpper
          i64.const 1
          i64.add
          local.set $fractionUpper
        end
      end
    end
    i64.const 0
    local.set $leadingZeros
    local.get $fractionUpper
    i64.eqz
    if
      local.get $fractionMiddle
      local.set $fractionUpper
      local.get $fractionLower
      local.set $fractionMiddle
      i64.const 64
      local.set $leadingZeros
    end
    local.get $fractionUpper
    i64.clz
    local.set $normalizing
    local.get $normalizing
    i64.const 0
    i64.ne
    if
      local.get $fractionUpper
      local.get $normalizing
      i64.shl
      local.get $fractionMiddle
      i64.const 64
      local.get $normalizing
      i64.sub
      i64.shr_u
      i64.or
      local.set $fractionUpper
      local.get $fractionMiddle
      local.get $normalizing
      i64.shl
      local.set $fractionMiddle
    end
    local.get $leadingZeros
    local.get $normalizing
    i64.add
    local.set $leadingZeros
    i64.const 970
    local.get $leadingZeros
    i64.sub
    i64.const 52
    i64.shl
    f64.reinterpret_i64
    local.set $unit
    local.get $fractionUpper
    i64.const 11
    i64.shr_u
    f64.convert_i64_u
    local.get $unit
    f64.mul
    local.set $fraction
    local.get $fractionUpper
    i64.const 2047
    i64.and
    i64.const 42
    i64.shl
    local.get $fractionMiddle
    i64.const 22
    i64.shr_u
    i64.or
    f64.convert_i64_u
    local.get $unit
    f64.mul
    f64.const 1.1102230246251565e-16
    f64.mul
    local.set $fractionTail
    local.get $fraction
    i64.reinterpret_f64
    i64.const -134217728
    i64.and
    f64.reinterpret_i64
    local.set $fractionUpperHalf
    local.get $fraction
    local.get $fractionUpperHalf
    f64.sub
    local.set $fractionLowerHalf
    local.get $fraction
    f64.const 1.5707963267948966
    f64.mul
    local.set $product
    local.get $fractionUpperHalf
    f64.const 1.5707963109016418
    f64.mul
    local.get $product
    f64.sub
    local.get $fractionUpperHalf
    f64.const 1.5893254712295857e-08
    f64.mul
    f64.add
    local.get $fractionLowerHalf
    f64.const 1.5707963109016418
    f64.mul
    f64.add
    local.get $fractionLowerHalf
    f64.const 1.5893254712295857e-08
    f64.mul
    f64.add
    local.set $productTail
    local.get $productTail
    local.get $fraction
    f64.const 6.123233995736766e-17
    f64.mul
    local.get $fractionTail
    f64.const 1.5707963267948966
    f64.mul
    f64.add
    f64.add
    local.set $productTail
    local.get $product
    local.get $productTail
    f64.add
    local.set $high
    local.get $productTail
    local.get $high
    local.get $product
    f64.sub
    f64.sub
    local.set $low
    local.get $isAboveHalf
    local.get $x
    f64.const 0
    f64.lt
    i32.ne
    if
      local.get $high
      f64.neg
      local.set $high
      local.get $low
      f64.neg
      local.set $low
    end
    local.get $x
    f64.const 0
    f64.lt
    if
      i32.const 0
      local.get $quadrant
      i32.sub
      local.set $quadrant
    end
    local.get $high
    local.get $low
    local.get $quadrant
  )
  (func $math64.sineKernel (;14;) (type 5) (param $x f64) (param $tail f64) (param $hasTail i32) (result f64)
    (local $square f64)
    (local $cube f64)
    (local $series f64)
    local.get $x
    local.get $x
    f64.mul
    local.set $square
    local.get $square
    local.get $x
    f64.mul
    local.set $cube
    f64.const 0.00833333333332249
    local.get $square
    f64.const -0.0001984126982985795
    local.get $square
    f64.const 2.7557313707070068e-06
    local.get $square
    f64.const -2.5050760253406863e-08
    local.get $square
    f64.const 1.58969099521155e-10
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    local.set $series
    local.get $hasTail
    i32.eqz
    if
      local.get $x
      local.get $cube
      f64.const -0.16666666666666632
      local.get $square
      local.get $series
      f64.mul
      f64.add
      f64.mul
      f64.add
      return
    end
    local.get $x
    local.get $square
    f64.const 0.5
    local.get $tail
    f64.mul
    local.get $cube
    local.get $series
    f64.mul
    f64.sub
    f64.mul
    local.get $tail
    f64.sub
    local.get $cube
    f64.const -0.16666666666666632
    f64.mul
    f64.sub
    f64.sub
  )
  (func $math64.cosineKernel (;15;) (type 1) (param $x f64) (param $tail f64) (result f64)
    (local $square f64)
    (local $fourth f64)
    (local $series f64)
    (local $halfSquare f64)
    (local $leading f64)
    local.get $x
    local.get $x
    f64.mul
    local.set $square
    local.get $square
    local.get $square
    f64.mul
    local.set $fourth
    local.get $square
    f64.const 0.0416666666666666
    local.get $square
    f64.const -0.001388888888887411
    local.get $square
    f64.const 2.480158728947673e-05
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    local.get $fourth
    local.get $fourth
    f64.mul
    f64.const -2.7557314351390663e-07
    local.get $square
    f64.const 2.087572321298175e-09
    local.get $square
    f64.const -1.1359647557788195e-11
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    local.set $series
    f64.const 0.5
    local.get $square
    f64.mul
    local.set $halfSquare
    f64.const 1
    local.get $halfSquare
    f64.sub
    local.set $leading
    local.get $leading
    f64.const 1
    local.get $leading
    f64.sub
    local.get $halfSquare
    f64.sub
    local.get $square
    local.get $series
    f64.mul
    local.get $x
    local.get $tail
    f64.mul
    f64.sub
    f64.add
    f64.add
  )
  (func $math64.tangentKernel (;16;) (type 5) (param $x f64) (param $tail f64) (param $direction i32) (result f64)
    (local $isNearEnd i32)
    (local $isNegative i32)
    (local $square f64)
    (local $fourth f64)
    (local $oddTerms f64)
    (local $evenTerms f64)
    (local $cube f64)
    (local $series f64)
    (local $tangent f64)
    (local $target f64)
    (local $folded f64)
    (local $tangentHigh f64)
    (local $tangentLow f64)
    (local $reciprocal f64)
    (local $reciprocalHigh f64)
    (local $error f64)
    local.get $x
    f64.abs
    f64.const 0.6743354797363281
    f64.ge
    local.set $isNearEnd
    local.get $x
    f64.const 0
    f64.lt
    local.set $isNegative
    local.get $isNearEnd
    if
      local.get $isNegative
      if
        local.get $x
        f64.neg
        local.set $x
        local.get $tail
        f64.neg
        local.set $tail
      end
      f64.const 0.7853981633974483
      local.get $x
      f64.sub
      f64.const 3.061616997868383e-17
      local.get $tail
      f64.sub
      f64.add
      local.set $x
      f64.const 0
      local.set $tail
    end
    local.get $x
    local.get $x
    f64.mul
    local.set $square
    local.get $square
    local.get $square
    f64.mul
    local.set $fourth
    f64.const 0.13333333333320124
    local.get $fourth
    f64.const 0.021869488294859542
    local.get $fourth
    f64.const 0.0035920791075913124
    local.get $fourth
    f64.const 0.0005880412408202641
    local.get $fourth
    f64.const 7.817944429395571e-05
    local.get $fourth
    f64.const -1.8558637485527546e-05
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
    local.set $oddTerms
    local.get $square
    f64.const 0.05396825397622605
    local.get $fourth
    f64.const 0.0088632398235993
    local.get $fourth
    f64.const 0.0014562094543252903
    local.get $fourth
    f64.const 0.0002464631348184699
    local.get $fourth
    f64.const 7.140724913826082e-05
    local.get $fourth
    f64.const 2.590730518636337e-05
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
    local.set $evenTerms
    local.get $square
    local.get $x
    f64.mul
    local.set $cube
    local.get $tail
    local.get $square
    local.get $cube
    local.get $oddTerms
    local.get $evenTerms
    f64.add
    f64.mul
    local.get $tail
    f64.add
    f64.mul
    f64.add
    local.set $series
    local.get $series
    f64.const 0.3333333333333341
    local.get $cube
    f64.mul
    f64.add
    local.set $series
    local.get $x
    local.get $series
    f64.add
    local.set $tangent
    local.get $isNearEnd
    if
      local.get $direction
      f64.convert_i32_s
      local.set $target
      local.get $target
      f64.const 2
      local.get $x
      local.get $tangent
      local.get $tangent
      f64.mul
      local.get $tangent
      local.get $target
      f64.add
      f64.div
      local.get $series
      f64.sub
      f64.sub
      f64.mul
      f64.sub
      local.set $folded
      local.get $isNegative
      if
        local.get $folded
        f64.neg
        return
      end
      local.get $folded
      return
    end
    local.get $direction
    i32.const 1
    i32.eq
    if
      local.get $tangent
      return
    end
    local.get $tangent
    i64.reinterpret_f64
    i64.const -4294967296
    i64.and
    f64.reinterpret_i64
    local.set $tangentHigh
    local.get $series
    local.get $tangentHigh
    local.get $x
    f64.sub
    f64.sub
    local.set $tangentLow
    f64.const -1
    local.get $tangent
    f64.div
    local.set $reciprocal
    local.get $reciprocal
    i64.reinterpret_f64
    i64.const -4294967296
    i64.and
    f64.reinterpret_i64
    local.set $reciprocalHigh
    f64.const 1
    local.get $reciprocalHigh
    local.get $tangentHigh
    f64.mul
    f64.add
    local.set $error
    local.get $reciprocalHigh
    local.get $reciprocal
    local.get $error
    local.get $reciprocalHigh
    local.get $tangentLow
    f64.mul
    f64.add
    f64.mul
    f64.add
  )
  (func $math64.sin (;17;) (type 0) (param $x f64) (result f64)
    (local $magnitude f64)
    (local $reduced.high f64)
    (local $reduced.low f64)
    (local $reduced.quadrant i32)
    (local f64 f64 i32)
    (local $quadrant i32)
    local.get $x
    f64.abs
    local.set $magnitude
    local.get $magnitude
    f64.const 0.7853981633974483
    f64.le
    if
      local.get $magnitude
      f64.const 1.4901161193847656e-08
      f64.lt
      if
        local.get $x
        return
      end
      local.get $x
      f64.const 0
      i32.const 0
      call $math64.sineKernel
      return
    end
    local.get $magnitude
    f64.const 1.7976931348623157e+308
    f64.le
    i32.eqz
    if
      local.get $x
      local.get $x
      f64.sub
      return
    end
    block
      local.get $x
      f64.abs
      f64.const 1.647099e+06
      f64.lt
      if
        local.get $x
        call $math64.reduceMedium
        local.set 7
        local.set 6
        local.set 5
        br 1
      end
      local.get $x
      call $math64.reduceLarge
      local.set 7
      local.set 6
      local.set 5
    end
    local.get 5
    local.get 6
    local.get 7
    local.set $reduced.quadrant
    local.set $reduced.low
    local.set $reduced.high
    local.get $reduced.quadrant
    i32.const 3
    i32.and
    local.set $quadrant
    local.get $quadrant
    i32.eqz
    if
      local.get $reduced.high
      local.get $reduced.low
      i32.const 1
      call $math64.sineKernel
      return
    end
    local.get $quadrant
    i32.const 1
    i32.eq
    if
      local.get $reduced.high
      local.get $reduced.low
      call $math64.cosineKernel
      return
    end
    local.get $quadrant
    i32.const 2
    i32.eq
    if
      local.get $reduced.high
      local.get $reduced.low
      i32.const 1
      call $math64.sineKernel
      f64.neg
      return
    end
    local.get $reduced.high
    local.get $reduced.low
    call $math64.cosineKernel
    f64.neg
  )
  (func $math64.cos (;18;) (type 0) (param $x f64) (result f64)
    (local $magnitude f64)
    (local $reduced.high f64)
    (local $reduced.low f64)
    (local $reduced.quadrant i32)
    (local f64 f64 i32)
    (local $quadrant i32)
    local.get $x
    f64.abs
    local.set $magnitude
    local.get $magnitude
    f64.const 0.7853981633974483
    f64.le
    if
      local.get $magnitude
      f64.const 7.450580596923828e-09
      f64.lt
      if
        f64.const 1
        return
      end
      local.get $x
      f64.const 0
      call $math64.cosineKernel
      return
    end
    local.get $magnitude
    f64.const 1.7976931348623157e+308
    f64.le
    i32.eqz
    if
      local.get $x
      local.get $x
      f64.sub
      return
    end
    block
      local.get $x
      f64.abs
      f64.const 1.647099e+06
      f64.lt
      if
        local.get $x
        call $math64.reduceMedium
        local.set 7
        local.set 6
        local.set 5
        br 1
      end
      local.get $x
      call $math64.reduceLarge
      local.set 7
      local.set 6
      local.set 5
    end
    local.get 5
    local.get 6
    local.get 7
    local.set $reduced.quadrant
    local.set $reduced.low
    local.set $reduced.high
    local.get $reduced.quadrant
    i32.const 3
    i32.and
    local.set $quadrant
    local.get $quadrant
    i32.eqz
    if
      local.get $reduced.high
      local.get $reduced.low
      call $math64.cosineKernel
      return
    end
    local.get $quadrant
    i32.const 1
    i32.eq
    if
      local.get $reduced.high
      local.get $reduced.low
      i32.const 1
      call $math64.sineKernel
      f64.neg
      return
    end
    local.get $quadrant
    i32.const 2
    i32.eq
    if
      local.get $reduced.high
      local.get $reduced.low
      call $math64.cosineKernel
      f64.neg
      return
    end
    local.get $reduced.high
    local.get $reduced.low
    i32.const 1
    call $math64.sineKernel
  )
  (func $math64.tan (;19;) (type 0) (param $x f64) (result f64)
    (local $magnitude f64)
    (local $reduced.high f64)
    (local $reduced.low f64)
    (local $reduced.quadrant i32)
    (local f64 f64 i32)
    local.get $x
    f64.abs
    local.set $magnitude
    local.get $magnitude
    f64.const 0.7853981633974483
    f64.le
    if
      local.get $magnitude
      f64.const 7.450580596923828e-09
      f64.lt
      if
        local.get $x
        return
      end
      local.get $x
      f64.const 0
      i32.const 1
      call $math64.tangentKernel
      return
    end
    local.get $magnitude
    f64.const 1.7976931348623157e+308
    f64.le
    i32.eqz
    if
      local.get $x
      local.get $x
      f64.sub
      return
    end
    block
      local.get $x
      f64.abs
      f64.const 1.647099e+06
      f64.lt
      if
        local.get $x
        call $math64.reduceMedium
        local.set 7
        local.set 6
        local.set 5
        br 1
      end
      local.get $x
      call $math64.reduceLarge
      local.set 7
      local.set 6
      local.set 5
    end
    local.get 5
    local.get 6
    local.get 7
    local.set $reduced.quadrant
    local.set $reduced.low
    local.set $reduced.high
    local.get $reduced.high
    local.get $reduced.low
    i32.const 1
    local.get $reduced.quadrant
    i32.const 1
    i32.and
    i32.const 1
    i32.shl
    i32.sub
    call $math64.tangentKernel
  )
  (func $math64.arcsineRatio (;20;) (type 0) (param $square f64) (result f64)
    (local $numerator f64)
    (local $denominator f64)
    local.get $square
    f64.const 0.16666666666666666
    local.get $square
    f64.const -0.3255658186224009
    local.get $square
    f64.const 0.20121253213486293
    local.get $square
    f64.const -0.04005553450067941
    local.get $square
    f64.const 0.0007915349942898145
    local.get $square
    f64.const 3.479331075960212e-05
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
    local.set $numerator
    f64.const 1
    local.get $square
    f64.const -2.403394911734414
    local.get $square
    f64.const 2.0209457602335057
    local.get $square
    f64.const -0.6882839716054533
    local.get $square
    f64.const 0.07703815055590194
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    local.set $denominator
    local.get $numerator
    local.get $denominator
    f64.div
  )
  (func $math64.asin (;21;) (type 0) (param $x f64) (result f64)
    (local $magnitude f64)
    (local $half f64)
    (local $ratio f64)
    (local $root f64)
    (local $result f64)
    (local $rootHigh f64)
    (local $rootLow f64)
    (local $first f64)
    (local $second f64)
    local.get $x
    f64.abs
    local.set $magnitude
    local.get $magnitude
    f64.const 1
    f64.lt
    i32.eqz
    if
      local.get $magnitude
      f64.const 1
      f64.eq
      if
        local.get $x
        f64.const 1.5707963267948966
        f64.mul
        local.get $x
        f64.const 6.123233995736766e-17
        f64.mul
        f64.add
        return
      end
      local.get $x
      local.get $x
      f64.sub
      local.get $x
      local.get $x
      f64.sub
      f64.div
      return
    end
    local.get $magnitude
    f64.const 0.5
    f64.lt
    if
      local.get $magnitude
      f64.const 1.4901161193847656e-08
      f64.lt
      if
        local.get $x
        return
      end
      local.get $x
      local.get $x
      local.get $x
      local.get $x
      f64.mul
      call $math64.arcsineRatio
      f64.mul
      f64.add
      return
    end
    f64.const 1
    local.get $magnitude
    f64.sub
    f64.const 0.5
    f64.mul
    local.set $half
    local.get $half
    call $math64.arcsineRatio
    local.set $ratio
    local.get $half
    f64.sqrt
    local.set $root
    f64.const 0
    local.set $result
    local.get $magnitude
    f64.const 0.975
    f64.ge
    if
      f64.const 1.5707963267948966
      f64.const 2
      local.get $root
      local.get $root
      local.get $ratio
      f64.mul
      f64.add
      f64.mul
      f64.const 6.123233995736766e-17
      f64.sub
      f64.sub
      local.set $result
    else
      local.get $root
      i64.reinterpret_f64
      i64.const -4294967296
      i64.and
      f64.reinterpret_i64
      local.set $rootHigh
      local.get $half
      local.get $rootHigh
      local.get $rootHigh
      f64.mul
      f64.sub
      local.get $root
      local.get $rootHigh
      f64.add
      f64.div
      local.set $rootLow
      f64.const 2
      local.get $root
      f64.mul
      local.get $ratio
      f64.mul
      f64.const 6.123233995736766e-17
      f64.const 2
      local.get $rootLow
      f64.mul
      f64.sub
      f64.sub
      local.set $first
      f64.const 0.7853981633974483
      f64.const 2
      local.get $rootHigh
      f64.mul
      f64.sub
      local.set $second
      f64.const 0.7853981633974483
      local.get $first
      local.get $second
      f64.sub
      f64.sub
      local.set $result
    end
    local.get $result
    local.get $x
    f64.copysign
  )
  (func $math64.acos (;22;) (type 0) (param $x f64) (result f64)
    (local $magnitude f64)
    (local $halfSum f64)
    (local $rootOfSum f64)
    (local $half f64)
    (local $root f64)
    (local $rootHigh f64)
    (local $rootLow f64)
    local.get $x
    f64.abs
    local.set $magnitude
    local.get $magnitude
    f64.const 1
    f64.lt
    i32.eqz
    if
      local.get $x
      f64.const 1
      f64.eq
      if
        f64.const 0
        return
      end
      local.get $x
      f64.const -1
      f64.eq
      if
        f64.const 3.141592653589793
        return
      end
      local.get $x
      local.get $x
      f64.sub
      local.get $x
      local.get $x
      f64.sub
      f64.div
      return
    end
    local.get $magnitude
    f64.const 0.5
    f64.lt
    if
      local.get $magnitude
      f64.const 6.938893903907228e-18
      f64.lt
      if
        f64.const 1.5707963267948966
        return
      end
      f64.const 1.5707963267948966
      local.get $x
      f64.const 6.123233995736766e-17
      local.get $x
      local.get $x
      local.get $x
      f64.mul
      call $math64.arcsineRatio
      f64.mul
      f64.sub
      f64.sub
      f64.sub
      return
    end
    local.get $x
    f64.const 0
    f64.lt
    if
      f64.const 1
      local.get $x
      f64.add
      f64.const 0.5
      f64.mul
      local.set $halfSum
      local.get $halfSum
      f64.sqrt
      local.set $rootOfSum
      f64.const 3.141592653589793
      f64.const 2
      local.get $rootOfSum
      local.get $halfSum
      call $math64.arcsineRatio
      local.get $rootOfSum
      f64.mul
      f64.const 6.123233995736766e-17
      f64.sub
      f64.add
      f64.mul
      f64.sub
      return
    end
    f64.const 1
    local.get $x
    f64.sub
    f64.const 0.5
    f64.mul
    local.set $half
    local.get $half
    f64.sqrt
    local.set $root
    local.get $root
    i64.reinterpret_f64
    i64.const -4294967296
    i64.and
    f64.reinterpret_i64
    local.set $rootHigh
    local.get $half
    local.get $rootHigh
    local.get $rootHigh
    f64.mul
    f64.sub
    local.get $root
    local.get $rootHigh
    f64.add
    f64.div
    local.set $rootLow
    f64.const 2
    local.get $rootHigh
    local.get $half
    call $math64.arcsineRatio
    local.get $root
    f64.mul
    local.get $rootLow
    f64.add
    f64.add
    f64.mul
  )
  (func $math64.atan (;23;) (type 0) (param $x f64) (result f64)
    (local $magnitude f64)
    (local $reference f64)
    (local $referenceLow f64)
    (local $argument f64)
    (local $isReduced i32)
    (local $square f64)
    (local $fourth f64)
    (local $evenTerms f64)
    (local $oddTerms f64)
    local.get $x
    f64.abs
    local.set $magnitude
    local.get $magnitude
    f64.const 7.378697629483821e+19
    f64.lt
    i32.eqz
    if
      local.get $x
      local.get $x
      f64.ne
      if
        local.get $x
        return
      end
      f64.const 1.5707963267948966
      local.get $x
      f64.copysign
      return
    end
    f64.const 0
    local.set $reference
    f64.const 0
    local.set $referenceLow
    local.get $x
    local.set $argument
    local.get $magnitude
    f64.const 0.4375
    f64.ge
    local.set $isReduced
    local.get $isReduced
    if
      local.get $magnitude
      f64.const 1.1875
      f64.lt
      if
        local.get $magnitude
        f64.const 0.6875
        f64.lt
        if
          f64.const 0.4636476090008061
          local.set $reference
          f64.const 2.2698777452961687e-17
          local.set $referenceLow
          f64.const 2
          local.get $magnitude
          f64.mul
          f64.const 1
          f64.sub
          f64.const 2
          local.get $magnitude
          f64.add
          f64.div
          local.set $argument
        else
          f64.const 0.7853981633974483
          local.set $reference
          f64.const 3.061616997868383e-17
          local.set $referenceLow
          local.get $magnitude
          f64.const 1
          f64.sub
          local.get $magnitude
          f64.const 1
          f64.add
          f64.div
          local.set $argument
        end
      else
        local.get $magnitude
        f64.const 2.4375
        f64.lt
        if
          f64.const 0.982793723247329
          local.set $reference
          f64.const 1.3903311031230998e-17
          local.set $referenceLow
          local.get $magnitude
          f64.const 1.5
          f64.sub
          f64.const 1
          f64.const 1.5
          local.get $magnitude
          f64.mul
          f64.add
          f64.div
          local.set $argument
        else
          f64.const 1.5707963267948966
          local.set $reference
          f64.const 6.123233995736766e-17
          local.set $referenceLow
          f64.const -1
          local.get $magnitude
          f64.div
          local.set $argument
        end
      end
    else
      local.get $magnitude
      f64.const 7.450580596923828e-09
      f64.lt
      if
        local.get $x
        return
      end
    end
    local.get $argument
    local.get $argument
    f64.mul
    local.set $square
    local.get $square
    local.get $square
    f64.mul
    local.set $fourth
    local.get $square
    f64.const 0.3333333333333293
    local.get $fourth
    f64.const 0.14285714272503466
    local.get $fourth
    f64.const 0.09090887133436507
    local.get $fourth
    f64.const 0.06661073137387531
    local.get $fourth
    f64.const 0.049768779946159324
    local.get $fourth
    f64.const 0.016285820115365782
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
    local.set $evenTerms
    local.get $fourth
    f64.const -0.19999999999876483
    local.get $fourth
    f64.const -0.11111110405462356
    local.get $fourth
    f64.const -0.0769187620504483
    local.get $fourth
    f64.const -0.058335701337905735
    local.get $fourth
    f64.const -0.036531572744216916
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    local.set $oddTerms
    local.get $isReduced
    i32.eqz
    if
      local.get $argument
      local.get $argument
      local.get $evenTerms
      local.get $oddTerms
      f64.add
      f64.mul
      f64.sub
      return
    end
    local.get $reference
    local.get $argument
    local.get $evenTerms
    local.get $oddTerms
    f64.add
    f64.mul
    local.get $referenceLow
    f64.sub
    local.get $argument
    f64.sub
    f64.sub
    local.get $x
    f64.copysign
  )
  (func $math64.atan2 (;24;) (type 1) (param $y f64) (param $x f64) (result f64)
    (local $isNegativeX i32)
    (local $magnitudeX f64)
    (local $magnitudeY f64)
    (local $exponentDifference i32)
    (local $angle f64)
    local.get $x
    local.get $x
    f64.ne
    if (result i32)
      i32.const 1
    else
      local.get $y
      local.get $y
      f64.ne
    end
    if
      local.get $x
      local.get $y
      f64.add
      return
    end
    local.get $x
    f64.const 1
    f64.eq
    if
      local.get $y
      call $math64.atan
      return
    end
    local.get $x
    i64.reinterpret_f64
    i64.const 63
    i64.shr_u
    i64.const 0
    i64.ne
    local.set $isNegativeX
    local.get $x
    f64.abs
    local.set $magnitudeX
    local.get $y
    f64.abs
    local.set $magnitudeY
    local.get $magnitudeY
    f64.const 0
    f64.eq
    if
      local.get $isNegativeX
      if
        f64.const 3.141592653589793
        local.get $y
        f64.copysign
        return
      end
      local.get $y
      return
    end
    local.get $magnitudeX
    f64.const 0
    f64.eq
    if
      f64.const 1.5707963267948966
      local.get $y
      f64.copysign
      return
    end
    local.get $magnitudeX
    f64.const inf
    f64.eq
    if
      local.get $magnitudeY
      f64.const inf
      f64.eq
      if
        local.get $isNegativeX
        if
          f64.const 2.356194490192345
          local.get $y
          f64.copysign
          return
        end
        f64.const 0.7853981633974483
        local.get $y
        f64.copysign
        return
      end
      local.get $isNegativeX
      if
        f64.const 3.141592653589793
        local.get $y
        f64.copysign
        return
      end
      f64.const 0
      local.get $y
      f64.copysign
      return
    end
    local.get $magnitudeY
    f64.const inf
    f64.eq
    if
      f64.const 1.5707963267948966
      local.get $y
      f64.copysign
      return
    end
    local.get $y
    i64.reinterpret_f64
    i64.const 32
    i64.shr_u
    i32.wrap_i64
    i32.const 20
    i32.shr_s
    i32.const 2047
    i32.and
    local.get $x
    i64.reinterpret_f64
    i64.const 32
    i64.shr_u
    i32.wrap_i64
    i32.const 20
    i32.shr_s
    i32.const 2047
    i32.and
    i32.sub
    local.set $exponentDifference
    f64.const 0
    local.set $angle
    local.get $exponentDifference
    i32.const 60
    i32.gt_s
    if
      f64.const 1.5707963267948966
      local.get $y
      f64.copysign
      return
    end
    local.get $isNegativeX
    if (result i32)
      local.get $exponentDifference
      i32.const -60
      i32.lt_s
    else
      i32.const 0
    end
    i32.eqz
    if
      local.get $y
      local.get $x
      f64.div
      f64.abs
      call $math64.atan
      local.set $angle
    end
    local.get $isNegativeX
    if
      f64.const 3.141592653589793
      local.get $angle
      f64.const 1.2246467991473532e-16
      f64.sub
      f64.sub
      local.set $angle
    end
    local.get $angle
    local.get $y
    f64.copysign
  )
  (func $math64.exp (;25;) (type 0) (param $x f64) (result f64)
    (local $magnitude f64)
    (local $high f64)
    (local $low f64)
    (local $exponent i32)
    (local $count f64)
    (local $square f64)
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
    f64.const 709.782712893384
    f64.gt
    if
      f64.const inf
      return
    end
    local.get $x
    f64.const -745.1332191019411
    f64.lt
    if
      f64.const 0
      return
    end
    local.get $x
    f64.abs
    local.set $magnitude
    local.get $x
    local.set $high
    f64.const 0
    local.set $low
    i32.const 0
    local.set $exponent
    local.get $magnitude
    f64.const 0.34657359027997264
    f64.gt
    if
      local.get $magnitude
      f64.const 1.0397207708399179
      f64.lt
      if
        i32.const 1
        local.set $exponent
        local.get $x
        f64.const 0
        f64.lt
        if
          i32.const -1
          local.set $exponent
        end
      else
        f64.const 1.4426950408889634
        local.get $x
        f64.mul
        f64.const 0.5
        local.get $x
        f64.copysign
        f64.add
        i32.trunc_sat_f64_s
        local.set $exponent
      end
      local.get $exponent
      f64.convert_i32_s
      local.set $count
      local.get $x
      local.get $count
      f64.const 0.6931471803691238
      f64.mul
      f64.sub
      local.set $high
      local.get $count
      f64.const 1.9082149292705877e-10
      f64.mul
      local.set $low
      local.get $high
      local.get $low
      f64.sub
      local.set $x
    else
      local.get $magnitude
      f64.const 3.725290298461914e-09
      f64.lt
      if
        f64.const 1
        local.get $x
        f64.add
        return
      end
    end
    local.get $x
    local.get $x
    f64.mul
    local.set $square
    local.get $x
    local.get $square
    f64.const 0.16666666666666602
    local.get $square
    f64.const -0.0027777777777015593
    local.get $square
    f64.const 6.613756321437934e-05
    local.get $square
    f64.const -1.6533902205465252e-06
    local.get $square
    f64.const 4.1381367970572385e-08
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.sub
    local.set $series
    local.get $exponent
    i32.eqz
    if
      f64.const 1
      local.get $x
      local.get $series
      f64.mul
      local.get $series
      f64.const 2
      f64.sub
      f64.div
      local.get $x
      f64.sub
      f64.sub
      return
    end
    f64.const 1
    local.get $low
    local.get $x
    local.get $series
    f64.mul
    f64.const 2
    local.get $series
    f64.sub
    f64.div
    f64.sub
    local.get $high
    f64.sub
    f64.sub
    local.set $result
    local.get $result
    local.get $exponent
    call $math64.scaleByPowerOfTwo
  )
  (func $math64.log (;26;) (type 0) (param $x f64) (result f64)
    (local $bits i64)
    (local $exponent i32)
    (local $high i32)
    (local $isUpperHalf i32)
    (local $significandBits i64)
    (local $offset f64)
    (local $halfSquare f64)
    (local $ratio f64)
    (local $square f64)
    (local $fourth f64)
    (local $evenTerms f64)
    (local $oddTerms f64)
    (local $count f64)
    local.get $x
    i64.reinterpret_f64
    local.set $bits
    i32.const 0
    local.set $exponent
    local.get $bits
    i64.const 4503599627370496
    i64.lt_u
    if (result i32)
      i32.const 1
    else
      local.get $bits
      i64.const 63
      i64.shr_u
      i64.const 0
      i64.ne
    end
    if
      local.get $bits
      i64.const 1
      i64.shl
      i64.eqz
      if
        f64.const -inf
        return
      end
      local.get $bits
      i64.const 63
      i64.shr_u
      i64.const 0
      i64.ne
      if
        local.get $x
        local.get $x
        f64.sub
        f64.const 0
        f64.div
        return
      end
      i32.const -54
      local.set $exponent
      local.get $x
      f64.const 1.8014398509481984e+16
      f64.mul
      local.set $x
      local.get $x
      i64.reinterpret_f64
      local.set $bits
    else
      local.get $bits
      i64.const 9218868437227405312
      i64.ge_u
      if
        local.get $x
        return
      end
    end
    local.get $bits
    i64.const 32
    i64.shr_u
    i32.wrap_i64
    local.set $high
    local.get $exponent
    local.get $high
    i32.const 20
    i32.shr_s
    i32.const 1023
    i32.sub
    i32.add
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
    f64.const 0.5
    local.get $offset
    f64.mul
    local.get $offset
    f64.mul
    local.set $halfSquare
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
    local.get $square
    local.get $square
    f64.mul
    local.set $fourth
    local.get $fourth
    f64.const 0.3999999999940942
    local.get $fourth
    f64.const 0.22222198432149784
    local.get $fourth
    f64.const 0.15313837699209373
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    local.set $evenTerms
    local.get $square
    f64.const 0.6666666666666735
    local.get $fourth
    f64.const 0.2857142874366239
    local.get $fourth
    f64.const 0.1818357216161805
    local.get $fourth
    f64.const 0.14798198605116586
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    local.set $oddTerms
    local.get $exponent
    f64.convert_i32_s
    local.set $count
    local.get $ratio
    local.get $halfSquare
    local.get $oddTerms
    local.get $evenTerms
    f64.add
    f64.add
    f64.mul
    local.get $count
    f64.const 1.9082149292705877e-10
    f64.mul
    f64.add
    local.get $halfSquare
    f64.sub
    local.get $offset
    f64.add
    local.get $count
    f64.const 0.6931471803691238
    f64.mul
    f64.add
  )
  (func $math64.binaryLogarithm (;27;) (type 6) (param $magnitude f64) (result f64 f64)
    (local $exponent i32)
    (local $high i32)
    (local $fractionDigits i32)
    (local $interval i32)
    (local $center f64)
    (local $centerLogarithm f64)
    (local $centerLogarithmLow f64)
    (local $difference f64)
    (local $reciprocal f64)
    (local $ratio f64)
    (local $ratioHigh f64)
    (local $sumHigh f64)
    (local $sumLow f64)
    (local $ratioLow f64)
    (local $square f64)
    (local $series f64)
    (local $factorHigh f64)
    (local f64)
    (local $factorLow f64)
    (local $productHigh f64)
    (local $productLow f64)
    (local $scaledHigh f64)
    (local $scaledLow f64)
    (local $logarithmHigh f64)
    (local $logarithmLow f64)
    (local $count f64)
    (local $resultHigh f64)
    i32.const 0
    local.set $exponent
    local.get $magnitude
    i64.reinterpret_f64
    i64.const 32
    i64.shr_u
    i32.wrap_i64
    local.set $high
    local.get $high
    i32.const 1048576
    i32.lt_s
    if
      local.get $magnitude
      f64.const 9.007199254740992e+15
      f64.mul
      local.set $magnitude
      i32.const -53
      local.set $exponent
      local.get $magnitude
      i64.reinterpret_f64
      i64.const 32
      i64.shr_u
      i32.wrap_i64
      local.set $high
    end
    local.get $exponent
    local.get $high
    i32.const 20
    i32.shr_s
    i32.const 1023
    i32.sub
    i32.add
    local.set $exponent
    local.get $high
    i32.const 1048575
    i32.and
    local.set $fractionDigits
    local.get $fractionDigits
    i32.const 1072693248
    i32.or
    local.set $high
    i32.const 0
    local.set $interval
    local.get $fractionDigits
    i32.const 235662
    i32.gt_s
    if
      local.get $fractionDigits
      i32.const 767610
      i32.lt_s
      if
        i32.const 1
        local.set $interval
      else
        local.get $exponent
        i32.const 1
        i32.add
        local.set $exponent
        local.get $high
        i32.const 1048576
        i32.sub
        local.set $high
      end
    end
    local.get $high
    i64.extend_i32_u
    i64.const 32
    i64.shl
    local.get $magnitude
    i64.reinterpret_f64
    i64.const 4294967295
    i64.and
    i64.or
    f64.reinterpret_i64
    local.set $magnitude
    f64.const 1
    local.set $center
    f64.const 0
    local.set $centerLogarithm
    f64.const 0
    local.set $centerLogarithmLow
    local.get $interval
    i32.const 1
    i32.eq
    if
      f64.const 1.5
      local.set $center
      f64.const 0.5849624872207642
      local.set $centerLogarithm
      f64.const 1.350039202129749e-08
      local.set $centerLogarithmLow
    end
    local.get $magnitude
    local.get $center
    f64.sub
    local.set $difference
    f64.const 1
    local.get $magnitude
    local.get $center
    f64.add
    f64.div
    local.set $reciprocal
    local.get $difference
    local.get $reciprocal
    f64.mul
    local.set $ratio
    local.get $ratio
    i64.reinterpret_f64
    i64.const -4294967296
    i64.and
    f64.reinterpret_i64
    local.set $ratioHigh
    local.get $high
    i32.const 1
    i32.shr_s
    i32.const 536870912
    i32.or
    i32.const 524288
    i32.add
    local.get $interval
    i32.const 18
    i32.shl
    i32.add
    i64.extend_i32_u
    i64.const 32
    i64.shl
    f64.reinterpret_i64
    local.set $sumHigh
    local.get $magnitude
    local.get $sumHigh
    local.get $center
    f64.sub
    f64.sub
    local.set $sumLow
    local.get $reciprocal
    local.get $difference
    local.get $ratioHigh
    local.get $sumHigh
    f64.mul
    f64.sub
    local.get $ratioHigh
    local.get $sumLow
    f64.mul
    f64.sub
    f64.mul
    local.set $ratioLow
    local.get $ratio
    local.get $ratio
    f64.mul
    local.set $square
    local.get $square
    local.get $square
    f64.mul
    f64.const 0.5999999999999946
    local.get $square
    f64.const 0.4285714285785502
    local.get $square
    f64.const 0.33333332981837743
    local.get $square
    f64.const 0.272728123808534
    local.get $square
    f64.const 0.23066074577556175
    local.get $square
    f64.const 0.20697501780033842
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
    local.set $series
    local.get $series
    local.get $ratioLow
    local.get $ratioHigh
    local.get $ratio
    f64.add
    f64.mul
    f64.add
    local.set $series
    local.get $ratioHigh
    local.get $ratioHigh
    f64.mul
    local.set $square
    f64.const 3
    local.get $square
    f64.add
    local.get $series
    f64.add
    local.set 18
    local.get 18
    i64.reinterpret_f64
    i64.const -4294967296
    i64.and
    f64.reinterpret_i64
    local.set $factorHigh
    local.get $series
    local.get $factorHigh
    f64.const 3
    f64.sub
    local.get $square
    f64.sub
    f64.sub
    local.set $factorLow
    local.get $ratioHigh
    local.get $factorHigh
    f64.mul
    local.set $productHigh
    local.get $ratioLow
    local.get $factorHigh
    f64.mul
    local.get $factorLow
    local.get $ratio
    f64.mul
    f64.add
    local.set $productLow
    local.get $productHigh
    local.get $productLow
    f64.add
    local.set 18
    local.get 18
    i64.reinterpret_f64
    i64.const -4294967296
    i64.and
    f64.reinterpret_i64
    local.set $scaledHigh
    local.get $productLow
    local.get $scaledHigh
    local.get $productHigh
    f64.sub
    f64.sub
    local.set $scaledLow
    f64.const 0.9617967009544373
    local.get $scaledHigh
    f64.mul
    local.set $logarithmHigh
    f64.const -7.028461650952758e-09
    local.get $scaledHigh
    f64.mul
    local.get $scaledLow
    f64.const 0.9617966939259756
    f64.mul
    f64.add
    local.get $centerLogarithmLow
    f64.add
    local.set $logarithmLow
    local.get $exponent
    f64.convert_i32_s
    local.set $count
    local.get $logarithmHigh
    local.get $logarithmLow
    f64.add
    local.get $centerLogarithm
    f64.add
    local.get $count
    f64.add
    local.set 18
    local.get 18
    i64.reinterpret_f64
    i64.const -4294967296
    i64.and
    f64.reinterpret_i64
    local.set $resultHigh
    local.get $resultHigh
    local.get $logarithmLow
    local.get $resultHigh
    local.get $count
    f64.sub
    local.get $centerLogarithm
    f64.sub
    local.get $logarithmHigh
    f64.sub
    f64.sub
  )
  (func $math64.raiseTwo (;28;) (type 7) (param $sign f64) (param $y f64) (param $logarithm.high f64) (param $logarithm.low f64) (result f64)
    (local $yHigh f64)
    (local $productLow f64)
    (local $productHigh f64)
    (local $total f64)
    (local $exponent i32)
    (local $rounded f64)
    (local $reducedHigh f64)
    (local f64)
    (local $leading f64)
    (local $trailing f64)
    (local $argument f64)
    (local $argumentLow f64)
    (local $square f64)
    (local $series f64)
    (local $remainder f64)
    local.get $y
    i64.reinterpret_f64
    i64.const -4294967296
    i64.and
    f64.reinterpret_i64
    local.set $yHigh
    local.get $y
    local.get $yHigh
    f64.sub
    local.get $logarithm.high
    f64.mul
    local.get $y
    local.get $logarithm.low
    f64.mul
    f64.add
    local.set $productLow
    local.get $yHigh
    local.get $logarithm.high
    f64.mul
    local.set $productHigh
    local.get $productLow
    local.get $productHigh
    f64.add
    local.set $total
    local.get $total
    f64.const 1024
    f64.ge
    if
      local.get $total
      f64.const 1024
      f64.gt
      if (result i32)
        i32.const 1
      else
        local.get $productLow
        f64.const 8.008566259537294e-17
        f64.add
        local.get $total
        local.get $productHigh
        f64.sub
        f64.gt
      end
      if
        local.get $sign
        f64.const inf
        f64.mul
        return
      end
    else
      local.get $total
      f64.const -1075
      f64.le
      if
        local.get $total
        f64.const -1075
        f64.lt
        if (result i32)
          i32.const 1
        else
          local.get $productLow
          local.get $total
          local.get $productHigh
          f64.sub
          f64.le
        end
        if
          local.get $sign
          f64.const 0
          f64.mul
          return
        end
      end
    end
    i32.const 0
    local.set $exponent
    local.get $total
    f64.abs
    f64.const 0.5
    f64.gt
    if
      local.get $total
      f64.abs
      f64.const 0.5
      f64.add
      f64.floor
      local.get $total
      f64.copysign
      local.set $rounded
      local.get $rounded
      i32.trunc_sat_f64_s
      local.set $exponent
      local.get $productHigh
      local.get $rounded
      f64.sub
      local.set $productHigh
    end
    local.get $productLow
    local.get $productHigh
    f64.add
    local.set 11
    local.get 11
    i64.reinterpret_f64
    i64.const -4294967296
    i64.and
    f64.reinterpret_i64
    local.set $reducedHigh
    local.get $reducedHigh
    f64.const 0.6931471824645996
    f64.mul
    local.set $leading
    local.get $productLow
    local.get $reducedHigh
    local.get $productHigh
    f64.sub
    f64.sub
    f64.const 0.6931471805599453
    f64.mul
    local.get $reducedHigh
    f64.const -1.904654299957768e-09
    f64.mul
    f64.add
    local.set $trailing
    local.get $leading
    local.get $trailing
    f64.add
    local.set $argument
    local.get $trailing
    local.get $argument
    local.get $leading
    f64.sub
    f64.sub
    local.set $argumentLow
    local.get $argument
    local.get $argument
    f64.mul
    local.set $square
    local.get $argument
    local.get $square
    f64.const 0.16666666666666602
    local.get $square
    f64.const -0.0027777777777015593
    local.get $square
    f64.const 6.613756321437934e-05
    local.get $square
    f64.const -1.6533902205465252e-06
    local.get $square
    f64.const 4.1381367970572385e-08
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.add
    f64.mul
    f64.sub
    local.set $series
    local.get $argument
    local.get $series
    f64.mul
    local.get $series
    f64.const 2
    f64.sub
    f64.div
    local.get $argumentLow
    local.get $argument
    local.get $argumentLow
    f64.mul
    f64.add
    f64.sub
    local.set $remainder
    local.get $sign
    f64.const 1
    local.get $remainder
    local.get $argument
    f64.sub
    f64.sub
    local.get $exponent
    call $math64.scaleByPowerOfTwo
    f64.mul
  )
  (func $math64.pow (;29;) (type 1) (param $x f64) (param $y f64) (result f64)
    (local $magnitude f64)
    (local $magnitudeY f64)
    (local $isNegativeX i32)
    (local $isNegativeY i32)
    (local $isOddInteger i32)
    (local $isInteger i32)
    (local $special f64)
    (local $sign f64)
    (local $highY i32)
    (local $high i32)
    (local $isAboveOne i32)
    local.get $y
    f64.const 0
    f64.eq
    if (result i32)
      i32.const 1
    else
      local.get $x
      f64.const 1
      f64.eq
    end
    if
      f64.const 1
      return
    end
    local.get $x
    local.get $x
    f64.ne
    if (result i32)
      i32.const 1
    else
      local.get $y
      local.get $y
      f64.ne
    end
    if
      local.get $x
      local.get $y
      f64.add
      return
    end
    local.get $x
    f64.abs
    local.set $magnitude
    local.get $y
    f64.abs
    local.set $magnitudeY
    local.get $x
    i64.reinterpret_f64
    i64.const 63
    i64.shr_u
    i64.const 0
    i64.ne
    local.set $isNegativeX
    local.get $y
    f64.const 0
    f64.lt
    local.set $isNegativeY
    i32.const 0
    local.set $isOddInteger
    local.get $magnitudeY
    f64.const 9.007199254740992e+15
    f64.ge
    local.set $isInteger
    local.get $isInteger
    i32.eqz
    if (result i32)
      local.get $y
      f64.trunc
      local.get $y
      f64.eq
    else
      i32.const 0
    end
    if
      i32.const 1
      local.set $isInteger
      local.get $magnitudeY
      i64.trunc_sat_f64_s
      i64.const 1
      i64.and
      i32.wrap_i64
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
        f64.const 1
        return
      end
      local.get $magnitude
      f64.const 1
      f64.gt
      local.get $isNegativeY
      i32.ne
      if
        f64.const inf
        return
      end
      f64.const 0
      return
    end
    local.get $magnitudeY
    f64.const 1
    f64.eq
    if
      local.get $isNegativeY
      if
        f64.const 1
        local.get $x
        f64.div
        return
      end
      local.get $x
      return
    end
    local.get $y
    f64.const 2
    f64.eq
    if
      local.get $x
      local.get $x
      f64.mul
      return
    end
    local.get $y
    f64.const 0.5
    f64.eq
    if (result i32)
      local.get $isNegativeX
      i32.eqz
    else
      i32.const 0
    end
    if
      local.get $x
      f64.sqrt
      return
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
    if (result i32)
      i32.const 1
    else
      local.get $magnitude
      f64.const 1
      f64.eq
    end
    if
      local.get $magnitude
      local.set $special
      local.get $isNegativeY
      if
        f64.const 1
        local.get $special
        f64.div
        local.set $special
      end
      local.get $isNegativeX
      if
        local.get $magnitude
        f64.const 1
        f64.eq
        if (result i32)
          local.get $isInteger
          i32.eqz
        else
          i32.const 0
        end
        if
          local.get $x
          local.get $x
          f64.sub
          local.get $x
          local.get $x
          f64.sub
          f64.div
          return
        end
        local.get $isOddInteger
        if
          local.get $special
          f64.neg
          local.set $special
        end
      end
      local.get $special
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
      f64.sub
      local.get $x
      local.get $x
      f64.sub
      f64.div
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
    local.get $magnitudeY
    i64.reinterpret_f64
    i64.const 32
    i64.shr_u
    i32.wrap_i64
    local.set $highY
    local.get $highY
    i32.const 1105199104
    i32.gt_s
    if
      local.get $magnitude
      i64.reinterpret_f64
      i64.const 32
      i64.shr_u
      i32.wrap_i64
      local.set $high
      local.get $high
      i32.const 1072693248
      i32.ge_s
      local.set $isAboveOne
      local.get $highY
      i32.const 1139802112
      i32.gt_s
      if (result i32)
        i32.const 1
      else
        local.get $high
        i32.const 1072693247
        i32.lt_s
      end
      if (result i32)
        i32.const 1
      else
        local.get $high
        i32.const 1072693248
        i32.gt_s
      end
      if
        local.get $high
        i32.const 1072693248
        i32.gt_s
        if (result i32)
          i32.const 1
        else
          local.get $highY
          i32.const 1139802112
          i32.gt_s
          if (result i32)
            local.get $isAboveOne
            i32.const 0
            i32.ne
          else
            i32.const 0
          end
        end
        if
          i32.const 1
          local.set $isAboveOne
        else
          i32.const 0
          local.set $isAboveOne
        end
        local.get $isAboveOne
        local.get $isNegativeY
        i32.ne
        if
          local.get $sign
          f64.const inf
          f64.mul
          return
        end
        local.get $sign
        f64.const 0
        f64.mul
        return
      end
    end
    local.get $sign
    local.get $y
    local.get $magnitude
    call $math64.binaryLogarithm
    call $math64.raiseTwo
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
  (data (;0;) (i32.const 65544) ")\15DNn\83\f9\a2\c0\dd4\f5\d1W'\fcA\90C<\99\95b\dba\c5\bb\de\abcQ\fe\e0\d2MB:n$\b7\1c\92\d1\09\ea.I\06>\a7)\b1\1c\eb\1d\fe\84D\bb.\f55\82\e8A~_\b4&p\9c\e9\f49S\839\d6\919;(\f9\bd\8b_\84\9c\0f\98\05\de\ff\97\f8\1f\1fm\0aZ\8b\11/\ef\b7\09\cb'\cf~6m-\ea_\9ef?FO{\f1\e5\eb\c7\ba'u\ea\92R\8a\f79\07=\08]\8d\1f\b1_\fbk\abk{\fcF0\03V")
)
