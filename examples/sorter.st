PROGRAM Sorter

VAR_INPUT
    Button : BOOL;
    LimitSwitch : BOOL;
END_VAR

VAR_OUTPUT
    Motor : BOOL;
END_VAR

Motor := Button AND NOT LimitSwitch;

END_PROGRAM