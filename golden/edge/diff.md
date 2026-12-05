# L5X change report

| | Old | New |
|---|---|---|
| File | edge_old.L5X | edge_new.L5X |
| SHA-256 | 4aabbce74f05d7624156613c7289496e1a8e7b2693bb3a9f9733b09b029c3ed2 | 2210e0781fbf76816f08cf8f4acaae3bf9a136815cc6ed298af6704f2cc3c6b8 |
| Controller | DEMO_EDGE | DEMO_EDGE |
| Software revision | 32.02 | 32.02 |

changes: 32 (added 5, removed 4, changed 21, moved 2)

## Controller scope

| Code | Object | Field | Old | New |
|---|---|---|---|---|
| D003 | Pipe_Ref | AliasFor | Temp_C |  |
| D003 | Pipe_Ref | DataType |  | REAL |
| D003 | Pipe_Ref | TagType | Alias | Base |
| D003 | Temp_C | ExternalAccess | Read/Write | Read Only |
| D004 | Gate\|Open | description |  | Gate & door <open> "now" |
| D030 | Flow_Alm | HH | Flow very high | Flow very high – check pump |
| D030 | Flow_Alm | L | Flow low |  |
| D030 | Flow_Alm | LL |  | Flow low low |
| D031 | Flow_Alm | HHEnabled | true | false |
| D031 | Flow_Alm | LEnabled | false | true |
| D040 | udt_gone | removed | udt_gone |  |
| D040 | UDT_New | added |  | UDT_New |
| D041 | Fan_Ctrl | added |  | Fan_Ctrl |
| D050 | DEMO_EDGE | MinorRev | 2 | 3 |
| D050 | DEMO_EDGE | ProcessorType | DEMO-CPU-200 | DEMO-CPU-300 |

## Program alpha

| Code | Object | Field | Old | New |
|---|---|---|---|---|
| D001 | alpha/Count | added |  | Count |
| D012 | alpha | description | Alpha program | Alpha program, new text |
| D015 | alpha/Changer | type | RLL | ST |
| D028 | alpha/Flow | content | 49759eba28893f7a04979bcca054fb13220fa1dac5ec10b635a02d8158acdc74 | ca8781596d83ba138ae79d9149da8534be19b92913f0f5b2fb18781ad28c1a8a |
| D016 | alpha/Logic | description | Main logic | Main logic v2 |
| D021 | alpha/Logic rung 7 -> - | removed | MOV(1,X); |  |
| D022 | alpha/Logic rung 5 -> 3 | text | XIC(Long_Input_01)XIC(Long_Input_02)XIC(Long_Input_03)XIC(Long_Input_04)XIC(Long_Input_05)XIC(Long_Input_06)XIC(Long_Input_07)XIC(Long_Input_08)XIC(Long_Input_09)XIC(Long_Input_12)XIC(Long_Input_10)OTE(Long_Output_A); | XIC(Long_Input_01)XIC(Long_Input_02)XIC(Long_Input_03)XIC(Long_Input_04)XIC(Long_Input_05)XIC(Long_Input_06)XIC(Long_Input_07)XIC(Long_Input_08)XIC(Long_Input_09)XIC(Long_Input_12)XIC(Long_Input_11)OTE(Long_Output_B); |
| D022 | alpha/Logic rung 6 -> 4 | text | XIC(Guard_OK)OTE(Motor_Run); | XIC(Guard_OK)OTE(Aux_Run); |
| D023 | alpha/Logic rung 0 -> 6 | comment |  | moved nop |
| D023 | alpha/Logic rung 1 -> 7 | comment | first nop |  |
| D024 | alpha/Logic rung 0 -> 6 | moved | NOP(); | NOP(); |
| D024 | alpha/Logic rung 1 -> 7 | moved | NOP(); | NOP(); |
| D025 | alpha/Seq line - -> 3 | added |  | D := 40; |
| D026 | alpha/Seq line 0 -> - | removed | A := 1; |  |
| D027 | alpha/Seq line 3 -> 2 | text | D := 4; | A := 1; |

## Program Fresh

| Code | Object | Field | Old | New |
|---|---|---|---|---|
| D010 | Fresh | added |  | Fresh |

## Program Legacy

| Code | Object | Field | Old | New |
|---|---|---|---|---|
| D011 | Legacy | removed | Legacy |  |

This report lists differences only. It does not replace a review.
