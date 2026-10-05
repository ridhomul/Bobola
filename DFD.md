# Data Flow Diagram (DFD)
## Football Club Operation Platform (FCOP)

Dokumen ini memetakan aliran data pada platform operasional klub sepak bola terpadu, mulai dari **Context Diagram (Level 0)**, **DFD Level 1**, hingga rincian **DFD Level 2** untuk modul kritis.

## DFD LEVEL 0

``` mermaid
graph TD
    Admin[Admin System]
    Director[Sporting Director]
    Coach[Coach & Analyst]
    Medical[Medical Staff]
    Scout[Scout]
    Player[Player]
    
    Opta[Stats Provider: Opta / Wyscout]
    EPTS[EPTS / GPS Hardware]
    AuthService[External SSO / OIDC Provider]

    FCOP((0.0 Football Club Operation Platform))

    Admin -->|Kredensial, Config IAM, Policy| FCOP
    FCOP -->|Audit Log, SOC Alert, API Metrics| Admin

    Director -->|Approval Kontrak, Parameter Scouting| FCOP
    FCOP -->|Squad Overview, Financial Report, Contract Expiry Alert| Director

    Coach -->|Lineup, Taktik, Jadwal Latihan| FCOP
    FCOP -->|Statistik Pertandingan, Status Availability, Match Events| Coach

    Medical -->|Rekam Cedera, Program Rehab| FCOP
    FCOP -->|Laporan Kebugaran, Workload Injury Risk| Medical

    Scout -->|Laporan Player Target, Rating Scout| FCOP
    FCOP -->|Scouting Pipeline, Komparasi Statistik| Scout

    Player -->|Kuesioner Wellness, Input RPE| FCOP
    FCOP -->|Jadwal Pribadi, Video Klip Taktik, Stats Pribadi| Player

    Opta -->|Raw Match Event Data & Statistics| FCOP
    EPTS -->|Raw GPS/Biometric Metrics| FCOP
    AuthService -->|OIDC Auth Token & Identity Claims| FCOP
```

## DFD LEVEL 1

```mermaid
graph TB
    E_Admin[Admin System]
    E_Director[Sporting Director]
    E_Coach[Coach & Analyst]
    E_Medical[Medical Staff]
    E_Scout[Scout]
    E_Player[Player]
    E_Opta[Opta / Wyscout API]
    E_EPTS[EPTS / GPS Sensors]

    P1((1.0 Auth, IAM & Security))
    P2((2.0 Player & Squad Management))
    P3((3.0 Match & Tactical Operations))
    P4((4.0 Performance Analytics))
    P5((5.0 Medical & Fitness Tracking))
    P6((6.0 Contract & Financials))
    P7((7.0 Scouting & Recruitment))
    P8((8.0 Audit, SOC & Observability))

    D1[(D1: Users & IAM Store)]
    D2[(D2: Player Profiles Store)]
    D3[(D3: Matches & Tactics Store)]
    D4[(D4: Performance & Stats Store)]
    D5[(D5: Medical Records Store)]
    D6[(D6: Contracts & Financials Store)]
    D7[(D7: Scouting Pipeline Store)]
    D8[(D8: Audit & System Logs Store)]

    E_Admin -->|Configure Roles/Users| P1
    P1 -->|Store Credentials/Tokens| D1
    D1 -->|Validate Permissions| P1
    P1 -->|Role Session| E_Player
    P1 -->|Role Session| E_Coach

    E_Director -->|Input Bio / Status| P2
    P2 -->|Read / Write Bio| D2
    D2 -->|Player Profile Data| P2
    P2 -->|Player Bio Info| E_Coach

    E_Coach -->|Build Lineup & Tactics| P3
    P3 -->|Store Match & Tactics| D3
    E_Opta -->|Feed Match Events| P3
    P3 -->|Matchday Schedule & Tactics| E_Player

    E_EPTS -->|Upload GPS Data| P4
    E_Player -->|Submit RPE / Wellness| P4
    P4 -->|Store Performance Stats| D4
    D4 -->|Retrieve Stats| P4
    P4 -->|Performance Dashboard| E_Coach

    E_Medical -->|Record Injury & Rehab| P5
    P5 -->|Encrypted Medical Record| D5
    D5 -->|Retrieve Medical Data| P5
    P5 -->|Availability Status Only| P3

    E_Director -->|Manage Contract & Salary| P6
    P6 -->|Store Contract Data| D6
    D6 -->|Retrieve Expiry Dates| P6
    P6 -->|Expiry Alerts| E_Director

    E_Scout -->|Submit Target Reports| P7
    P7 -->|Store Candidate Info| D7
    D7 -->|Scouting Pipeline| P7
    P7 -->|Recruitment Overview| E_Director

    P1 -.->|Security Events| P8
    P5 -.->|Access Logs| P8
    P6 -.->|Contract Changes| P8
    P8 -->|Write Logs| D8
    D8 -->|Security Incident Metrics| P8
    P8 -->|SOC Alerts & Audit Trail| E_Admin
```

## DFD LEVEL 2

```mermaid
graph TB
    E_Coach[Coach & Analyst]
    E_Opta[Opta / Wyscout API]
    E_Player[Player]
    
    D3[(D3: Matches & Tactics Store)]
    D5[(D5: Medical Records Store)]

    P3_1((3.1 Schedule & Fixture Mgmt))
    P3_2((3.2 Lineup & Tactical Board Builder))
    P3_3((3.3 Live Match Events Ingestion))
    P3_4((3.4 Post-Match Reporting))

    E_Coach -->|Input Match Calendar| P3_1
    P3_1 -->|Save Fixture| D3
    
    D5 -->|Check Availability Status| P3_2
    E_Coach -->|Create Formation & Instructions| P3_2
    P3_2 -->|Save Tactical Setup| D3
    D3 -->|Fetch Tactical Clip/Instructions| E_Player

    E_Opta -->|Stream Opta Events| P3_3
    P3_3 -->|Store Live Events| D3

    D3 -->|Aggregate Event Stats| P3_4
    P3_4 -->|Generated Match Report| E_Coach
```
```mermaid
graph TB
    E_Medical[Medical Staff]
    E_Player[Player]
    E_Coach[Coach & Analyst]
    
    D2[(D2: Player Profiles Store)]
    D5[(D5: Medical Records Store)]

    P5_1((5.1 Medical Record & Injury Entry))
    P5_2((5.2 Rehab & Recovery Tracking))
    P5_3((5.3 Availability Status Aggregator))

    E_Medical -->|Input Injury Diagnosis & Notes| P5_1
    D2 -->|Fetch Player Identity| P5_1
    P5_1 -->|Encrypted Record Write| D5

    E_Medical -->|Update Rehab Milestones| P5_2
    E_Player -->|Submit Pain / Readiness Scale| P5_2
    P5_2 -->|Update Recovery Log| D5

    D5 -->|Read Current Injury Status| P5_3
    P5_3 -->|Publish Fit/Injured/Doubtful Status| E_Coach
    P5_3 -->|Full Medical History| E_Medical
```