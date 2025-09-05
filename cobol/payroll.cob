       IDENTIFICATION DIVISION.
       PROGRAM-ID. Payroll.

       ENVIRONMENT DIVISION.
       INPUT-OUTPUT SECTION.
       FILE-CONTROL.
           SELECT EMP-FILE ASSIGN TO 'data/employees.txt'
               ORGANIZATION IS LINE SEQUENTIAL.
           SELECT PAYROLL-FILE ASSIGN TO 'data/payroll_report.csv'
               ORGANIZATION IS LINE SEQUENTIAL.

       DATA DIVISION.
       FILE SECTION.
       FD EMP-FILE
           RECORD CONTAINS 80 CHARACTERS
           BLOCK CONTAINS 0 RECORDS
           DATA RECORD IS EMP-REC.
       01 EMP-REC PIC X(80).

       FD PAYROLL-FILE
           RECORD CONTAINS 80 CHARACTERS
           DATA RECORD IS PAY-REC.
       01 PAY-REC PIC X(80).

       WORKING-STORAGE SECTION.
       01 WS-ID        PIC 9(3).
       01 WS-NAME      PIC X(20).
       01 WS-HOURS     PIC 9(3).
       01 WS-RATE      PIC 9(5)V99.
       01 WS-PAY       PIC 9(6)V99.
       01 WS-COMMA     PIC X VALUE ",".
       01 WS-LINE      PIC X(80).
       01 EOF-FLAG     PIC X(3) VALUE "NO".

       PROCEDURE DIVISION.
       MAIN-PROCESS.
           OPEN INPUT EMP-FILE
                OUTPUT PAYROLL-FILE

           PERFORM UNTIL EOF-FLAG = "YES"
               READ EMP-FILE
                   AT END
                       MOVE "YES" TO EOF-FLAG
                   NOT AT END
                       UNSTRING EMP-REC DELIMITED BY ","
                           INTO WS-ID WS-NAME WS-HOURS WS-RATE
                       COMPUTE WS-PAY = WS-HOURS * WS-RATE
                       STRING WS-ID WS-COMMA WS-NAME WS-COMMA
                              WS-HOURS WS-COMMA WS-RATE WS-COMMA
                              WS-PAY DELIMITED BY SIZE
                              INTO PAY-REC
                       WRITE PAY-REC
               END-READ
           END-PERFORM

           CLOSE EMP-FILE
           CLOSE PAYROLL-FILE

           STOP RUN.
