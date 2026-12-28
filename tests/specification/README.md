# WebAssembly 공식 명세 대조 시험

루트에서 `go test -count=1 -v ./tests/specification`을 실행한다. Go 1.27.5와 Node.js v26.12.1에서 확인했다. Node.js 또는 시험 묶음이 없으면 건너뛴다.

## 시험 자료

[WebAssembly/testsuite](https://github.com/WebAssembly/testsuite/tree/a8101597d3c3c660086c3cd1eedee608ff18d3c3)의 2025-09-11 커밋을 사용한다. WebAssembly 3.0 시험이 루트에 합쳐지기 전 버전이다. Apache-2.0 라이선스는 묶음 안의 LICENSE에 있다. 기본 설정에서는 시험 묶음을 별도로 내려받는다.

자료가 없을 때만 저장소 루트에서 다음 명령으로 준비한다.

```sh
git clone --filter=blob:none --no-checkout https://github.com/WebAssembly/testsuite.git tests/specification/testdata/testsuite
git -C tests/specification/testdata/testsuite checkout --detach a8101597d3c3c660086c3cd1eedee608ff18d3c3
```

## 결과

루트의 148개 파일과 `proposals/relaxed-simd`의 7개 파일을 검사한다. 집계 단위는 스크립트의 최상위 명령이며 등록과 단독 호출도 포함한다.

| 명령 | 통과 | 실패 | 건너뜀 |
|---|---:|---:|---:|
| module | 1,607 | 0 | 0 |
| assert_return | 45,819 | 0 | 0 |
| assert_invalid | 2,146 | 0 | 0 |
| assert_malformed | 1,810 | 0 | 0 |
| assert_trap | 2,442 | 0 | 0 |
| assert_unlinkable | 83 | 0 | 0 |
| assert_exhaustion | 15 | 0 | 0 |
| invoke | 155 | 0 | 0 |
| register | 22 | 0 | 0 |
| 합계 | 54,099 | 0 | 0 |

[coverage.txt](coverage.txt)의 각 행에는 파일명, 전체 명령 수, 바이너리 입력의 시작 줄 번호가 순서대로 들어 있다. 명령 수나 바이너리 목록이 바뀌면 시험이 실패한다.

바이너리 788건 중 디코딩 가능한 69건은 재인코딩한 바이트 전체를 원본과 비교한다. 정상 모듈 63건은 검증 후 원본과 재인코딩본을 모두 Node에서 컴파일한다. 후속 호출에는 재인코딩본을 쓴다. 6건은 바이트 비교를 통과한 뒤 검증기가 거부해야 한다. 나머지 719건은 디코딩 단계에서 거부해야 하는 형식 오류이므로 재인코딩 대상에서 제외한다.

내부 함수 `wasm.DecodeModule`은 사용자 정의 섹션의 이름, 본문 바이트와 위치를 보존한다. 같은 이름이 반복되거나 이름이 비어 있어도 순서를 유지한다. 기존의 'name' 섹션은 이름 생성 옵션과 관계없이 보존한다.

일반 인코더가 생략하는 빈 표준 섹션, 길게 표기한 LEB128, 지역 변수 묶음 등은 해당 섹션의 내용이 바뀌지 않았을 때 원본 표기를 유지한다. 수정된 섹션은 현재 모듈 값으로 다시 인코딩한다. 지역 변수 선언을 펼칠 때 메모리 사용을 제한하기 위해 모듈당 최대 16,777,216개를 허용한다.

텍스트 모듈은 조립과 검증을 거쳐 출력 후 재조립한 바이트와 디코딩 후 재인코딩한 바이트를 각각 비교한다. 잘못된 모듈 중 `assert_invalid`는 조립에서 7건, 검증에서 2,133건을 거부했다. `assert_malformed`는 모두 조립 단계에서 거부했다. Node에서 실행하는 명령은 파일 안의 순서를 유지한다. 숫자는 Node가 독립적으로 읽고 부동소수 및 SIMD 함수 인자와 결과는 정수 비트로 전달한다. 트랩은 예외 유형을 확인하며 메시지 문구는 비교하지 않는다.

이번 대조로 문자열 구분자 누락과 CR 단독 줄바꿈 뒤에 이어지는 명령 처리 오류를 고쳤다. 회귀 시험은 `internal/wat/tokenizer_test.go`에 있다.

## 모듈 수정과 메타데이터

`DecodeModule`은 디코딩한 항목에 원래 위치를 연결한다. `Encode`는 수정된 모듈의 가져오기와 정의 순서를 바탕으로 인덱스를 다시 계산한다. 원본 `CustomSections[].Payload`는 수정하지 않는다. 갱신된 바이트는 인코딩 결과에 들어간다.

| 대상 | 처리 |
|---|---|
| `name` | 함수, 타입, 테이블, 메모리, 전역, 요소·데이터 세그먼트의 이름을 현재 인덱스에 연결한다. 지역 변수와 레이블 이름은 함수별로 갱신한다. 삭제된 항목은 빼고 새 인덱스 순으로 정렬한다. |
| `metadata.code.branch_hint` | 함수 인덱스와 분기 위치를 갱신한다. 바이트 위치는 실제 인코딩된 지역 변수 선언 시작점을 기준으로 한다. |
| 별도 형식 | 디코딩한 섹션의 `Remap` 콜백에 전달되는 `MetadataIndices.Lookup`으로 이전 인덱스에 대응하는 현재 인덱스와 항목의 존재 여부를 얻을 수 있다. 콜백은 입력을 변경하지 않고 병렬 호출에 안전해야 한다. |
| 해석하지 않는 형식 | 별도 콜백이 없으면 원문 바이트를 유지한다. |

항목을 이동할 때는 디코딩한 구조체 값을 그대로 옮긴다. 새 구조체는 새 항목으로 처리한다. 같은 항목을 복제하면 첫 번째 사본에 기존 이름을 연결한다. 같은 타입의 지역 변수 교환이나 반복되는 블록의 변경은 아래의 편집 메서드로 기록한다.

## 실행 참조 갱신

`wasm.DecodeModule`, `wat.Assemble`, `bokki.Compile`은 모듈을 반환하기 전에 인덱스를 기록한다. Go 구조체로 직접 만든 모듈은 첫 수정 전에 `module.TrackReferences()`를 한 번 호출한다.

`wasm.Validate`, `wasm.Encode`, `wasm.EncodeChecked`, `wat.Print`는 출력 전에 같은 규칙으로 참조를 계산한다. `module.ResolveReferences(pool)`로 갱신한 읽기 전용 뷰를 얻을 수 있다. 원본 구조체와 명령 바이트는 변경하지 않는다.

| 위치 | 갱신 대상 |
|---|---|
| 모듈 | 내보내기, 시작 함수, 가져온 함수와 정의한 함수의 타입 |
| 함수 본문 | 직접·간접 호출, 함수 참조, 블록 타입, 상대 분기 깊이, 매개변수와 지역 변수, 전역, 테이블, 요소와 데이터 세그먼트 |
| 초기화 | 전역 초기값, 활성 세그먼트의 대상과 오프셋, 요소의 함수 목록과 참조 표현식 |

- 기존 항목은 구조체 값을 그대로 이동한다. 기존 본문, 초기화 표현식, 요소의 함수 목록 안에 있는 인덱스는 수정 전 번호로 해석한다. 새로 삽입한 구조체의 참조는 현재 번호로 해석한다. 시작 함수나 내보내기 등 단일 인덱스 필드 값을 직접 바꾼 경우에도 현재 번호를 쓴다.
- 구분하기 어려운 변경을 나누어 처리하려면 한 번 인코딩하고 다시 디코딩해 기준을 갱신한다. WebAssembly 2.0의 메모리 명령은 메모리 0만 사용할 수 있다.
- 참조 대상이 삭제된 경우 검증은 `V0114`를 보고한다. `EncodeChecked`는 오류를 반환하고 `Encode`와 `wat.Print`는 nil을 반환한다. 타입과 스택 규칙은 별도로 `Validate`에서 확인한다.

### 블록과 지역 변수 편집

추적 중인 함수에서 아래 메서드를 사용한다. 각 메서드는 실패하면 오류를 반환한다. 실제 참조 번호는 검증·출력할 때 계산한다.

| 메서드 | 동작 |
|---|---|
| `function.SwapLocals(first, second)` | 매개변수를 제외한 `Locals`의 0부터 시작하는 두 위치를 교환한다. 타입과 이름이 같거나 이름이 없어도 `local.get`, `local.set`, `local.tee`와 디버그 이름이 원래 변수를 따라간다. |
| `function.WrapBlock(start, end, opcode, blockType)` | 현재 `Code`의 바이트 구간 `[start, end)`에 `block`, `loop`, `if` 중 하나와 닫는 `end`를 추가한다. 명령 경계에서 시작하고 끝나며 내부 블록이 모두 닫혀야 한다. `if` 조건과 블록의 입출력은 호출자가 준비한다. |
| `function.UnwrapBlock(start)` | 시작 바이트 위치의 여는 명령과 짝이 되는 `end`를 제거한다. `else`가 있는 `if`는 어느 쪽을 유지할지 알 수 없어 거부한다. |

`br`, `br_if`와 `br_table`의 각 항목과 기본 분기는 원래의 목표 레이블을 따라간다. 함수 자체로 나가는 분기도 포함한다. 목표 블록이 제거되거나 더 이상 분기를 둘러싸지 않으면 `V0114`가 발생한다.

원시 `Code`를 직접 수정한 경우 열리는 블록의 종류와 분기 명령 바이트를 기준으로 공통 앞뒤 구간을 유지하고 나머지는 같은 값의 등장 순서로 대응한다. 이 방식으로는 동일한 블록을 어느 위치에 추가했는지 항상 구분할 수 없다. 특히 같은 타입 두 개를 `Locals`에서 직접 맞바꾸면 배열 값이 전혀 달라지지 않으므로 `SwapLocals`를 사용해야 한다.

관련 시험은 `go test ./internal/wasm -run 'SwapIdentical|BranchTableEdit|BranchScopeEdits|RejectBrokenControl|DepthAndLocal|BranchMetadataAnd|BranchWrapIf'`로 실행한다.

실행 시험은 `go test ./internal/wasm -run 'Edited|DeletedReference|EditAcross|AssembledReference|EditPadded'`로 실행한다.

회귀 시험은 `go test ./internal/wasm -run 'Metadata|BranchHint'`로 실행한다. 형식은 [WebAssembly 이름 섹션](https://webassembly.github.io/spec/core/appendix/custom.html)과 [분기 힌트 제안서](https://github.com/WebAssembly/branch-hinting/blob/main/proposals/branch-hinting/Overview.md)를 참고했다.
