# L5X change report

| | Old | New |
|---|---|---|
| File | line_v1.L5X | line_v2.L5X |
| SHA-256 | b28e0425970623de9be08364f516a6714eb3ae1f828861f8d6cfd35bc2c5b44b | 861e794a14f099e79626f139c07294f301dd5aba51695bfd563e4f4c0f5cb3d1 |
| Controller | DEMO_PLC1 | DEMO_PLC1 |
| Software revision | 33.01 | 34.01 |

changes: 19 (added 5, removed 3, changed 10, moved 1)

## Controller scope

| Code | Object | Field | Old | New |
|---|---|---|---|---|
| D001 | Aux_Run | added |  | Aux_Run |
| D002 | Old_Spare | removed | Old_Spare |  |
| D003 | Line_Speed | DataType | INT | DINT |
| D004 | HMI_Setpoint | description | Line speed setpoint from HMI | Line speed setpoint from operator panel |
| D005 | Motor_Run | name | motor_run | Motor_Run |
| D030 | Tank_Level_Alm | H | Tank level high | Tank level high - check inlet valve |
| D031 | Tank_Level_Alm | LLEnabled | false | true |
| D040 | Recipe_Data | added |  | Recipe_Data |
| D050 | DEMO_PLC1 | SoftwareRevision | 33.01 | 34.01 |

## Program MainProgram

| Code | Object | Field | Old | New |
|---|---|---|---|---|
| D025 | MainProgram/Calc line - -> 4 | added |  | Calc_Done := 1; |
| D027 | MainProgram/Calc line 0 -> 0 | text | Line_Rate := Line_Speed * 2; | Line_Rate := Line_Speed * 3; |
| D013 | MainProgram/Diag | added |  | Diag |
| D020 | MainProgram/MainRoutine rung - -> 2 | added |  | XIC(Line_Enable)ONS(Start_Storage)OTE(Start_Pulse); |
| D021 | MainProgram/MainRoutine rung 5 -> - | removed | XIC(Old_Spare)OTE(Spare_Out); |  |
| D022 | MainProgram/MainRoutine rung 4 -> 5 | text | XIC(Guard_OK)OTE(Motor_Run); | XIC(Guard_OK)OTE(Aux_Run); |
| D023 | MainProgram/MainRoutine rung 3 -> 4 | comment | Guard check | Guard door check before start |
| D024 | MainProgram/MainRoutine rung 6 -> 8 | moved | GRT(Tank_Level,80.0)OTE(Tank_High); | GRT(Tank_Level,80.0)OTE(Tank_High); |
| D014 | MainProgram/OldTest | removed | OldTest |  |

## Program Packaging

| Code | Object | Field | Old | New |
|---|---|---|---|---|
| D012 | Packaging | description | Case packer | Case packer and labeler |

This report lists differences only. It does not replace a review.
