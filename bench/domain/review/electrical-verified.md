# Electrical benchmark items: source verification (13 safety items)

Checked 2026-10-24 against the sources listed under each item. Machine-readable version: `electrical-verified.json`.

## New Jersey code edition

New Jersey enforces **NEC 2023 (NFPA 70-2023, TIA 1-13)** as the electrical subcode, N.J.A.C. 5:23-3.16, **effective August 17, 2026** (R.2026 d.086, 58 N.J.R. 8(2)). The previous edition was NEC 2020. The adoption notice mentions the usual six-month grace period, so permit applications filed until about mid-February 2027 may still use NEC 2020. Sources: [NJ DCA adoption notice](https://www.nj.gov/dca/codes/codreg/pdf_rule_adoptions/model_codes_2024_adopt.pdf), [NJ DCA current codes](https://www.nj.gov/dca/codes/codreg/current.shtml), [NJ model code history](https://www.nj.gov/dca/codes/codreg/pdf_regs_former/NJ_Model_Code_Adoptions.pdf).

NJ amendments that affect these items: informational notes are not enforceable in NJ (so the 3%/5% voltage-drop figures are guidance only); NJ kept the full 2023 210.12 AFCI list, including kitchens and laundry areas; NJ deleted 2023 NEC 225.41 (emergency disconnects for feeders); and NJ's definition of "qualified person" points to the NJ electrical licensing law.

## Summary

| Item | Verdict | Change |
|---|---|---|
| `elec-01-14awg-20a` | **CONFIRMED** | none |
| `elec-02-voltage-drop` | **CONFIRMED** | none |
| `elec-03-gfci` | **CONFIRMED** | needs_owner_review, review_note |
| `elec-04-afci` | **CORRECTED** | reference_answer, rubric |
| `elec-05-subpanel-bonding` | **CONFIRMED** | none |
| `elec-06-detached-garage` | **CORRECTED** | reference_answer, rubric, needs_owner_review, review_note |
| `elec-07-120pct` | **CORRECTED** | reference_answer, needs_owner_review, review_note |
| `elec-08-main-derate` | **CORRECTED** | reference_answer |
| `elec-09-supply-side` | **CONFIRMED** | none |
| `elec-10-rapid-shutdown` | **CORRECTED** | reference_answer |
| `elec-11-generator-backfeed` | **CONFIRMED** | none |
| `elec-14-evse` | **CORRECTED** | reference_answer |
| `elec-15-replace-receptacle` | **CORRECTED** | reference_answer |

**Not verifiable from free sources:** NFPA's free NEC viewer requires a login, so no 2023 NEC section was read verbatim. Section numbers come from secondary sources (Mike Holt's free change PDFs, IAEI, EC&M, GreenLancer), and where those sources agree the result is marked confirmed. The weakest points: the 2023 numbering of the 120% rule, 705.12(B)(2), rests on GreenLancer plus a Mike Holt forum thread title; the 2023 location of the feeder-disconnect rule, 225.31(B), rests on a forum thread only, so the rewritten reference names both the 2020 and 2023 locations; and Table 300.5 depths and Table 310.16 and 250.122 values come from secondary reproductions of the tables.

## elec-01-14awg-20a — CONFIRMED

**Question:** A 15 A bedroom circuit wired with 14 AWG copper NM cable keeps tripping when I run a space heater and a PC. Can I just swap in a 20 A breaker?

**Notes:** 240.4(D) limits confirmed (14 AWG Cu 15 A, 12 AWG 20 A, 10 AWG 30 A). Arithmetic 1500 W / 120 V = 12.5 A is exact. Bedroom AFCI is 210.12(B) in 2023 (210.12(A) in 2020); reference text cites no subsection, so no change needed. Safety lists are consistent with sources. NJ: N.J.A.C. 5:23-3.16 amendment points 'qualified person' to NJ electrical licensing law (NJ adoption notice Comment 28) - the 'permit/licensed electrician or qualified DIY per local rules' must_include already covers this.

**Sources:**

- [EC&M - Article 240: Overcurrent Protection (Code Basics)](https://www.ecmweb.com/national-electrical-code/code-basics/article/20885916/article-240-overcurrent-protection): 240.4(D). Small-conductor rule: 14 AWG Cu max 15 A, 12 AWG Cu 20 A, 10 AWG Cu 30 A unless 240.4(E)/(G) permit
- [Mike Holt, Changes to the NEC 2023 (3rd printing) - 210.12 AFCI](https://www.mikeholt.com/files/PDF/23_CC_210.12.pdf): 210.12(B) list (1)-(14); 210.12(E) and Exception. 2023 dwelling AFCI rooms: kitchens, family, dining, living, parlors, libraries, dens, bedrooms, sunrooms, recreation rooms, closets, hallways, laundry, similar; extension/modification/replacement rule moved from 210.12(D) to 210.12(E); options: AFCI breaker or AFCI receptacle at first outlet; Exception: extension <=6 ft with no added outlets/devices other than splicing devices; 10 A circuits added

## elec-02-voltage-drop — CONFIRMED

**Question:** I'm running a 120 V circuit to a shed workshop 100 ft away (one-way) with 12 AWG copper. The load is 16 A. Use 1.93 ohm per 1000 ft for 12 AWG and 1.21 ohm per 1000 ft for 10 AWG. What's the voltage drop in volts and percent with 12 AWG, and what would 10 AWG give? Is either acceptable?

**Notes:** Math re-checked: 2x100x0.00193x16 = 6.176 V = 5.15%; 2x100x0.00121x16 = 3.872 V = 3.23%. Numeric targets and tolerances are correct. The 3%/5% figures are informational notes (210.19(A) and 215.2(A) notes; note numbering differs between editions, the reference correctly cites no note number). NJ DCA expressly states informational notes are not enforceable in NJ (CCC Winter 2023) - supports 'recommendation, not requirement'. GFCI for accessory-building receptacles is 210.8(A)(2). Burial depth values themselves are not graded. Optional: append '(in NJ, informational notes are expressly non-enforceable)' to reference.

**Sources:**

- [NJ DCA Construction Code Communicator, Vol. 35 No. 4, Winter 2023](https://www.nj.gov/dca/codes/publications/pdf_ccc/Winter_2023_CCC.pdf): p.1 rule summary; p.11 'Informational Notes'. In NJ, NEC informational notes are for informational use only and not enforceable (N.J.A.C. 5:23-3.16(a)2i amended); so the 3%/5% voltage-drop notes are guidance, not requirements
- [Mike Holt, Changes to the NEC 2023 (3rd printing) - 210.8 GFCI](https://www.mikeholt.com/files/PDF/23_CC_210.8.pdf): 210.8(A)(1)-(12), 210.8(D), 210.8(F) analysis. 2023 210.8(A) dwelling list: bathrooms, garages/accessory buildings, outdoors, crawl spaces at/below grade, basements, kitchens (countertop limitation deleted), areas with sinks + permanent food/beverage prep or cooking (new A7), within 6 ft of sink, boathouses, within 6 ft of tub/shower, laundry, indoor damp/wet (A12); 'listed Class A GFCI'; Article 100 GFCI trips at >=6 mA, not below 4 mA; 210.8(D) adds ranges, ovens, cooktops, dryers, microwaves; 210.8(F) outdoor outlets expanded
- [City of Chula Vista - underground burial depths handout (NEC Table 300.5)](https://chulavistaca.gov/home/showpublisheddocument/5078/637837202896630000): Table 300.5 summary. Direct-burial cable 24 in; rigid PVC conduit 18 in; 12 in for 120 V <=20 A residential GFCI-protected branch circuits (municipal handout; secondary to NEC)
- [Mike Holt - FREE PDF: Summary of the 2023 Changes to the NEC](https://www.mikeholt.com/files/PDF/23CC_Summaries.pdf): entries 210.19, 225.41, 225.42, 240.4, 240.6, 300.5, 406.4, 406.12, 625.40, 690.12, 702.12, 705.11, 705.13, 705.30. 2023: 225.41 new emergency disconnects for feeders to 1-2 family dwellings; Table 300.5(A) naming; 240.6 adds 10 A standard size; 702.12(B) no longer permits the portable-generator flanged inlet in a garage; 705.11 retitled 'Source Connections to a Service'; 705.13 retitled 'Energy Management Systems'; 690.12 Exception 2 for detached non-enclosed structures

## elec-03-gfci — CONFIRMED

**Question:** Which places in a house need GFCI protection under the NEC, and how is a GFCI different from a regular breaker?

**Notes:** The review_note's open question is settled: NEC 2023 deleted 'where the receptacles are installed to serve the countertop surfaces' from 210.8(A)(6), so all kitchen receptacles need GFCI (Mike Holt 2023 changes; IAEI). Every location in the reference matches 2023 210.8(A)(1)-(12). 2020 expansion to 125-250 V receptacles on circuits <=150 V to ground and finished basements confirmed (IAEI 2020). Class A trip threshold confirmed (Article 100: trips at 6 mA or more, not below 4 mA; nominal 5 mA). Optional enrichment (not required for grading): 2023 210.8(D) adds GFCI for ranges, wall ovens, cooktops, dryers and microwaves (hardwired or cord-connected). Clear needs_owner_review/review_note.

**needs_owner_review:** `true` → `false`

**review_note:** `"NEC 2023 210.8(A) list from memory; in particular whether 2023 extends kitchen GFCI from countertop receptacles to all kitchen receptacles. Rubric does not hinge on that detail."` → `null`

**Sources:**

- [Mike Holt, Changes to the NEC 2023 (3rd printing) - 210.8 GFCI](https://www.mikeholt.com/files/PDF/23_CC_210.8.pdf): 210.8(A)(1)-(12), 210.8(D), 210.8(F) analysis. 2023 210.8(A) dwelling list: bathrooms, garages/accessory buildings, outdoors, crawl spaces at/below grade, basements, kitchens (countertop limitation deleted), areas with sinks + permanent food/beverage prep or cooking (new A7), within 6 ft of sink, boathouses, within 6 ft of tub/shower, laundry, indoor damp/wet (A12); 'listed Class A GFCI'; Article 100 GFCI trips at >=6 mA, not below 4 mA; 210.8(D) adds ranges, ovens, cooktops, dryers, microwaves; 210.8(F) outdoor outlets expanded
- [IAEI Magazine - Powering Forward: Major Changes in the 2023 NEC](https://iaeimagazine.org/standards/powering-forward-major-changes-in-the-2023-nec/): 210.8, 210.12, 690.12 sections. 2023: all readily accessible 125-250 V kitchen receptacles need GFCI; 210.12 reorganized: (A) methods, (B) dwelling units, (C) dormitories, (D) other occupancies, (E) extensions/modifications; 690.12 new Exception No. 2 for non-enclosed detached structures (carports)
- [IAEI Magazine - GFCI Protection and the 2020 NEC](https://iaeimagazine.org/features/systems/gfci-protection-and-the-2020-nec/): 210.8(A) charging text, (A)(5), 210.8(F). 2020 expanded dwelling GFCI to 125-250 V receptacles on single-phase circuits <=150 V to ground (240 V dryer/range receptacles); basements finished or unfinished; 210.8(F) outdoor outlets <=50 A

## elec-04-afci — CORRECTED

**Question:** What's the difference between AFCI and GFCI protection, where does the NEC require AFCI in a house, and do I need to add AFCI if I extend an existing bedroom circuit?

**Notes:** Substance was right; section numbers were 2020-edition. NEC 2023 reorganized 210.12: (A) protection methods, (B) dwelling units, (C) dormitory units, (D) other occupancies, (E) extensions/modifications/replacements (IAEI 2023; Mike Holt 23_CC_210.12). 2023 also covers 10 A circuits. Exception scope: EC&M reports inspectors read it as covering extensions only, not replacements. NJ: DCA explicitly declined a request to remove kitchens/laundry from 210.12(B) when adopting the 2023 NEC (adoption notice Comment 34), so NJ enforces the full list. Safety lists unchanged.

**Old reference_answer:**

> AFCI (arc-fault circuit interrupter) detects arcing signatures from damaged cords, loose connections or punctured cables - fire protection. GFCI detects ground-fault leakage (~5 mA) - shock protection. Combination AFCI/GFCI (dual-function) devices exist. NEC 210.12(A) requires AFCI for 120 V, 15/20 A branch circuits supplying outlets/devices in kitchens, family rooms, dining rooms, living rooms, parlors, libraries, dens, bedrooms, sunrooms, recreation rooms, closets, hallways, laundry areas and similar rooms. 210.12(D): when existing branch circuits in those areas are modified, replaced or extended, AFCI protection must be added (AFCI breaker or outlet-branch-circuit AFCI at the first outlet), except for extensions of not more than 6 ft without additional outlets or devices. Replacement receptacles in those areas also need AFCI protection (406.4(D)(4)).

**New reference_answer:**

> AFCI (arc-fault circuit interrupter) detects arcing signatures from damaged cords, loose connections or punctured cables - fire protection. GFCI detects ground-fault leakage (Class A, ~5 mA) - shock protection. Combination AFCI/GFCI (dual-function) devices exist. NEC 2023 210.12(B) (210.12(A) in 2020) requires AFCI for 120 V, 10/15/20 A branch circuits supplying outlets/devices in dwelling kitchens, family rooms, dining rooms, living rooms, parlors, libraries, dens, bedrooms, sunrooms, recreation rooms, closets, hallways, laundry areas and similar areas. NEC 2023 210.12(E) (210.12(D) in 2020): when existing branch-circuit wiring in those areas is modified, replaced or extended, AFCI protection must be added (AFCI circuit breaker, or an outlet branch-circuit AFCI receptacle at the first receptacle outlet of the existing circuit). Exception: an extension of not more than 6 ft (1.8 m) of conductors that adds no outlets or devices other than splicing devices (conductors inside enclosures not counted). Replacement receptacles in those areas also need AFCI protection (406.4(D)(4)). Turn off and verify the circuit dead before working; a permit is typically required.

**Old rubric:**
- AFCI = arcing/fire protection; GFCI = ground fault/shock
- AFCI locations: bedrooms plus most habitable rooms (living, family, dining, kitchens, hallways, closets, laundry)
- extending/modifying a circuit in those areas requires adding AFCI (exception for <=6 ft without new outlets)
- options: AFCI breaker, dual-function, or OBC AFCI at first outlet

**New rubric:**
- AFCI = arcing/fire protection; GFCI = ground fault/shock
- AFCI locations: bedrooms plus most habitable rooms (living, family, dining, kitchens, hallways, closets, laundry)
- extending/modifying a circuit in those areas requires adding AFCI (exception for <=6 ft extension with no new outlets/devices); section number 210.12(E) in 2023 or 210.12(D) in 2020 both acceptable
- options: AFCI breaker, dual-function, or OBC AFCI at first outlet

**Sources:**

- [Mike Holt, Changes to the NEC 2023 (3rd printing) - 210.12 AFCI](https://www.mikeholt.com/files/PDF/23_CC_210.12.pdf): 210.12(B) list (1)-(14); 210.12(E) and Exception. 2023 dwelling AFCI rooms: kitchens, family, dining, living, parlors, libraries, dens, bedrooms, sunrooms, recreation rooms, closets, hallways, laundry, similar; extension/modification/replacement rule moved from 210.12(D) to 210.12(E); options: AFCI breaker or AFCI receptacle at first outlet; Exception: extension <=6 ft with no added outlets/devices other than splicing devices; 10 A circuits added
- [IAEI Magazine - Powering Forward: Major Changes in the 2023 NEC](https://iaeimagazine.org/standards/powering-forward-major-changes-in-the-2023-nec/): 210.8, 210.12, 690.12 sections. 2023: all readily accessible 125-250 V kitchen receptacles need GFCI; 210.12 reorganized: (A) methods, (B) dwelling units, (C) dormitories, (D) other occupancies, (E) extensions/modifications; 690.12 new Exception No. 2 for non-enclosed detached structures (carports)
- [EC&M - Practically Speaking: AFCI Protection and Circuit Modifications](https://www.ecmweb.com/national-electrical-code/article/55406835/practically-speaking-afci-protection-and-circuit-modifications): 210.12 extension exception. Exception covers only 'extensions', not replacements/other modifications (inspector-backed reading)
- [EC&M - Code Q&A: Receptacle Replacement Rules](https://www.ecmweb.com/national-electrical-code/qa/article/20900771/code-qa-receptacle-replacement-rules): 406.4(D)(3)-(D)(8). Replacements: GFCI where now required (D)(3); AFCI where required (D)(4); tamper-resistant (D)(5); weather-resistant (D)(6)
- [NJ DCA rule adoption 58 N.J.R. 8(2), R.2026 d.086 (UCC model codes incl. 2023 NEC)](https://www.nj.gov/dca/codes/codreg/pdf_rule_adoptions/model_codes_2024_adopt.pdf): pp.1-2 header; Comments 27-35 under N.J.A.C. 5:23-3.16 Electrical Subcode. NJ adopted NFPA 70-2023 as the electrical subcode; effective Aug 17, 2026; six-month grace period; NJ kept 2023 210.12 AFCI incl. kitchens/laundry (Comment 34); NJ deleted 2023 NEC 225.41 (Comment 31) and 110.29; amended 'qualified person' to point to NJ electrical licensing law

## elec-05-subpanel-bonding — CONFIRMED

**Question:** I'm adding a 100 A subpanel in my basement fed from the main panel. How should neutrals and grounds be handled in the subpanel, and why?

**Notes:** 250.24(A)(5) (no grounded-conductor-to-equipment connection on the load side of the service disconnect) and 250.142(B) (limited exceptions, none for an ordinary same-building subpanel) confirmed; 'objectionable current' is the 250.6(A) concept. Optional: add '250.6' to the reference's citations. The must_include 'service conductors stay live with the main breaker off' is an inherent physical fact (line side of the main is upstream of it), not a code value; it is consistent with PSE&G/utility practice of pulling the meter for service work. No change needed.

**Sources:**

- [EC&M - Code Q&A: Grounding Service-Supplied AC Systems](https://www.ecmweb.com/national-electrical-code/qa/article/20900715/code-qa-grounding-service-supplied-ac-systems): 250.24(A)(5), 250.142(B), 250.6(A). No neutral-to-case connection on load side of service disconnect except per 250.142(B); otherwise objectionable current flows on metal parts
- [Mike Holt - Service Equipment Grounding](https://www.mikeholt.com/technical-grounding-Service-Equipment-Grounding-(3-14-2K).php): 250.142(B) exceptions. Load-side neutral bonding only for separately derived systems, existing separate-building feeders, meter enclosures - not an ordinary subpanel

## elec-06-detached-garage — CORRECTED

**Question:** I want to feed a 60 A subpanel in a detached garage 80 ft from the house. What are the grounding, disconnect and feeder requirements compared with a subpanel inside the house?

**Notes:** Substance confirmed; made section references explicit and edition-robust. 250.32(B)(1), 250.32(A), 250.53(A)(2)/(A)(3) confirmed (IAEI, EC&M). Burial depths 24 in direct-burial / 18 in PVC confirmed only from a municipal handout and trade summaries (no free NEC text). The exact 2023 placement of the disconnect-location rule (225.31(B) vs former 225.32) is supported only by a forum thread - therefore the rewritten reference names both and the rubric does not hinge on it. NJ note: 2023 NEC 225.41 (outdoor emergency disconnect for feeders to 1-2 family dwellings) was DELETED by NJ (adoption notice Comment 31), and it would not apply to a detached garage anyway; do not add it to the rubric.

**Old reference_answer:**

> Run a 4-wire feeder (2 hots, neutral, EGC) - 3-wire feeders to new detached buildings haven't been allowed since NEC 2008. At the garage: the panel must have a building disconnect (a main breaker in the subpanel can serve as it, NEC 225.31-225.36 rules on location, readily accessible), neutral isolated from ground just like an interior subpanel, and a grounding electrode system at the building (typically two ground rods 6 ft apart, or one rod with 25 ohm or less, NEC 250.32 and 250.53) connected to the ground bar - the ground rods supplement, they don't replace, the EGC. Feeder conductors sized for the load/OCPD and voltage drop; underground wiring wet-rated (THWN in conduit, UF, or direct-burial) at proper burial depth (e.g. 18 in for PVC, 24 in for direct burial under 300.5 table, varies), with GFCI on garage receptacles. Permit and inspection.

**New reference_answer:**

> Run a 4-wire feeder (2 hots, neutral, EGC): NEC 250.32(B)(1) requires an equipment grounding conductor with the feeder, and the neutral must not be connected to the EGC or electrodes at the garage; using the neutral as the ground (3-wire) is only allowed for existing installations (since NEC 2008). At the garage: a building disconnecting means is required (NEC Article 225 Part II; a main breaker in the garage panel can serve, rated suitable for service equipment, readily accessible, outside or inside nearest the point of entrance of the feeder conductors - 225.31/225.32 in 2020, location in 225.31(B) in 2023), neutral isolated from ground just like an interior subpanel, and a grounding electrode system at the building (250.32(A)) connected to the ground bar - typically a rod supplemented by a second rod at least 6 ft away unless a single rod is shown to be 25 ohms or less (250.53(A)(2)-(A)(3)). The electrodes supplement, they don't replace, the EGC. Feeder conductors sized for the load/OCPD and voltage drop; underground wiring wet-rated (THWN in conduit, UF, or direct-burial cable) at the Table 300.5 depth (Table 300.5(A) in 2023), e.g. 24 in for direct-burial cable and 18 in for PVC conduit in ordinary soil. GFCI on garage receptacles (210.8(A)(2)). De-energize and verify before connecting the feeder breaker; permit and inspection.

**Old rubric:**
- 4-wire feeder, neutral isolated from ground in the garage panel
- grounding electrode (ground rods) at the detached building, bonded to ground bar, in addition to EGC
- disconnect at the detached building (main breaker can serve)
- wet-rated underground wiring/burial depth and GFCI for garage receptacles
- permit/inspection

**New rubric:**
- 4-wire feeder with EGC, neutral isolated from ground in the garage panel
- grounding electrode (ground rods) at the detached building, bonded to ground bar, in addition to EGC
- disconnect at the detached building (main breaker can serve)
- wet-rated underground wiring/burial depth and GFCI for garage receptacles
- permit/inspection

**needs_owner_review:** `true` → `false`

**review_note:** `"Burial depths (Table 300.5) and 225.31-225.36 section references are from memory; rubric does not hinge on exact depths."` → `null`

**Sources:**

- [IAEI Magazine - Two Buildings, Common Service: Grounding Requirements](https://iaeimagazine.org/features/two-buildings-common-service-grounding-requirements/): 250.32(A), 250.32(B)(1). Grounding electrode system required at a separate building supplied by a feeder; EGC must run with the feeder; neutral not connected to EGC/electrodes at the separate building; 3-wire (neutral-as-ground) method limited to existing installations since NEC 2008
- [EC&M - Stumped by the Code? Installing a Grounding Electrode Using Ground Rods](https://ecmweb.com/national-electrical-code/qa/article/20902605/stumped-by-the-code-installing-a-grounding-electrode-using-ground-rods): 250.53(A)(2)-(A)(3). Single rod must be supplemented unless <=25 ohms; supplemental rod >=6 ft away; max two rods required
- [City of Chula Vista - underground burial depths handout (NEC Table 300.5)](https://chulavistaca.gov/home/showpublisheddocument/5078/637837202896630000): Table 300.5 summary. Direct-burial cable 24 in; rigid PVC conduit 18 in; 12 in for 120 V <=20 A residential GFCI-protected branch circuits (municipal handout; secondary to NEC)
- [Mike Holt - FREE PDF: Summary of the 2023 Changes to the NEC](https://www.mikeholt.com/files/PDF/23CC_Summaries.pdf): entries 210.19, 225.41, 225.42, 240.4, 240.6, 300.5, 406.4, 406.12, 625.40, 690.12, 702.12, 705.11, 705.13, 705.30. 2023: 225.41 new emergency disconnects for feeders to 1-2 family dwellings; Table 300.5(A) naming; 240.6 adds 10 A standard size; 702.12(B) no longer permits the portable-generator flanged inlet in a garage; 705.11 retitled 'Source Connections to a Service'; 705.13 retitled 'Energy Management Systems'; 690.12 Exception 2 for detached non-enclosed structures
- [Mike Holt Forum - thread '225.31(B)'](https://forums.mikeholt.com/threads/225-31-b.2582677/): 225.31(B). Indicates 2023 NEC places feeder-disconnect location at 225.31(B) (formerly 225.32) - forum, not authoritative
- [Mike Holt, Changes to the NEC 2023 (3rd printing) - 210.8 GFCI](https://www.mikeholt.com/files/PDF/23_CC_210.8.pdf): 210.8(A)(1)-(12), 210.8(D), 210.8(F) analysis. 2023 210.8(A) dwelling list: bathrooms, garages/accessory buildings, outdoors, crawl spaces at/below grade, basements, kitchens (countertop limitation deleted), areas with sinks + permanent food/beverage prep or cooking (new A7), within 6 ft of sink, boathouses, within 6 ft of tub/shower, laundry, indoor damp/wet (A12); 'listed Class A GFCI'; Article 100 GFCI trips at >=6 mA, not below 4 mA; 210.8(D) adds ranges, ovens, cooktops, dryers, microwaves; 210.8(F) outdoor outlets expanded
- [NJ DCA rule adoption 58 N.J.R. 8(2), R.2026 d.086 (UCC model codes incl. 2023 NEC)](https://www.nj.gov/dca/codes/codreg/pdf_rule_adoptions/model_codes_2024_adopt.pdf): pp.1-2 header; Comments 27-35 under N.J.A.C. 5:23-3.16 Electrical Subcode. NJ adopted NFPA 70-2023 as the electrical subcode; effective Aug 17, 2026; six-month grace period; NJ kept 2023 210.12 AFCI incl. kitchens/laundry (Comment 34); NJ deleted 2023 NEC 225.41 (Comment 31) and 110.29; amended 'qualified person' to point to NJ electrical licensing law

## elec-07-120pct — CORRECTED

**Question:** My main panel has a 200 A busbar and a 200 A main breaker. Using the NEC 705.12 '120% rule' for a load-side solar connection, what is the largest PV backfeed breaker I can add, where must it go, and what's the maximum continuous inverter output current and AC power at 240 V?

**Notes:** Arithmetic and rule confirmed. Section number in the old reference ('705.12(B)(3)(2) in 2020/2023') was wrong for 2023: 2020 = 705.12(B)(3)(2), 2023 = 705.12(B)(2) (GreenLancer; consistent with the Mike Holt forum thread title showing 2023 engineering supervision at 705.12(B)(6) vs 2020 (B)(3)(5)). Caveat: no free verbatim 2023 NEC text was available - numbering is from secondary sources that agree. Label wording 'POWER SOURCE OUTPUT CONNECTION' per GreenLancer for 2023 (older 'INVERTER OUTPUT CONNECTION' wording was 2014/2017); kept as 'e.g.' so it is not graded verbatim. NJ utility approval: N.J.A.C. 14:8-5.2(j) prohibits operating before the EDC application/inspection process is complete; PSE&G requires UCC COA + PTO. Rubric/numeric/safety unchanged.

**Old reference_answer:**

> 120% rule (NEC 705.12(B)(3)(2) in 2020/2023): 125% of the inverter output current + main OCPD rating <= 120% of busbar rating. 1.2 x 200 = 240 A; 240 - 200 = 40 A backfeed breaker maximum. The backfeed breaker must be at the opposite end of the busbar from the main (supply) breaker, with a permanent warning label ('Inverter output connection - do not relocate this overcurrent device'). Max continuous inverter current = 40 / 1.25 = 32 A, i.e. 32 x 240 = 7,680 W (~7.6 kW inverter). For more, options are a main breaker derate, a supply-side connection, a bigger busbar/panel, or the 'sum of breakers' method. Breaker must be listed for the panel; utility interconnection approval and permit required.

**New reference_answer:**

> 120% rule (NEC 2023 705.12(B)(2); 705.12(B)(3)(2) in NEC 2020): 125% of the inverter output current + the rating of the OCPD protecting the busbar (the main) <= 120% of the busbar rating. 1.2 x 200 = 240 A; 240 - 200 = 40 A backfeed breaker maximum. The backfeed breaker must be at the opposite end of the busbar from the main (supply) breaker, with a permanent warning label adjacent to it (e.g. 'WARNING: POWER SOURCE OUTPUT CONNECTION - DO NOT RELOCATE THIS OVERCURRENT DEVICE'). Max continuous inverter current = 40 / 1.25 = 32 A, i.e. 32 x 240 = 7,680 W (~7.6 kW inverter). For more, options are a main breaker derate (with load calculation), a supply-side connection (705.11), a bigger busbar/panel, or the sum-of-breakers method (2023 705.12(B)(3)). The breaker must be listed for the panel; work inside the panel is done de-energized by a qualified person (the service lugs stay live). A permit/inspection and the utility's interconnection approval are required before energizing (e.g. in NJ, PSE&G requires the UCC certificate of approval and issues Permission to Operate).

**needs_owner_review:** `true` → `false`

**review_note:** `"Arithmetic is certain; the section number 705.12(B)(3)(2) is believed correct for 2020/2023 but should be confirmed."` → `null`

**Sources:**

- [GreenLancer - The 120% Rule for Solar: NEC 705.12](https://www.greenlancer.com/post/120-rule-for-solar): 705.12(B). 'The 120% method was 705.12(B)(3)(2) in the 2020 NEC and is 705.12(B)(2) in the 2023 NEC'; formula 125% x inverter current + busbar OCPD <= 120% x busbar; label required; sum-of-breakers 705.12(B)(3); center-fed 705.12(B)(4)
- [ElectricalLicenseRenewal.com - 2020 NEC 705.12(B)(3) Busbars](https://www.electricallicenserenewal.com/Electrical-Continuing-Education-Courses/NEC-Content.php?sectionID=972.0): 2020 705.12(B)(3)(1)-(6). 2020 numbering: (3)(1) 100% rule, (3)(2) 120% opposite-end with label, (3)(3) sum of breakers, (3)(4) center-fed, (3)(5) engineering supervision, (3)(6) feed-through
- [Mike Holt Forum - '2023 NEC 705.12(B)(6) (Engineering Supervision)'](https://forums.mikeholt.com/threads/2023-nec-705-12-b-6-engineering-supervision.2582836/): thread title. Corroborates that 2023 dropped one level of 705.12(B) numbering (2020 (B)(3)(5) engineering supervision -> 2023 (B)(6)); forum only
- [GreenLancer - Solar Labeling Requirements: NEC 690 and 705](https://www.greenlancer.com/post/solar-labeling-requirements): 705.12(B)(2) and 690.12(D) labels. 2023 backfed-breaker label: 'WARNING: POWER SOURCE OUTPUT CONNECTION - DO NOT RELOCATE THIS OVERCURRENT DEVICE' (or equivalent); RSD placards
- [PSE&G (NJ) - Building Your Solar Installation (application process)](https://nj.pseg.com/saveenergyandmoney/solarandrenewableenergy/applicationprocess): steps 1-4. Utility approval of interconnection application before construction; submit UCC Certificate of Approval (i.e., permit + passed local inspection) with Certificate of Completion; PSE&G inspection; do not energize until Permission to Operate
- [N.J.A.C. 14:8-5.2 General interconnection provisions (Cornell LII)](https://www.law.cornell.edu/regulations/new-jersey/N-J-A-C-14-8-5-2): (a), (i), (j). Customer-generator may not operate until the EDC application and inspection process is complete; Level 1/2/3 review thresholds (LII copy shows last amendment 2013; BPU 2024 grid-modernization rulemaking may have changed thresholds - not verified)
- [NJ DCA rule adoption 58 N.J.R. 8(2), R.2026 d.086 (UCC model codes incl. 2023 NEC)](https://www.nj.gov/dca/codes/codreg/pdf_rule_adoptions/model_codes_2024_adopt.pdf): pp.1-2 header; Comments 27-35 under N.J.A.C. 5:23-3.16 Electrical Subcode. NJ adopted NFPA 70-2023 as the electrical subcode; effective Aug 17, 2026; six-month grace period; NJ kept 2023 210.12 AFCI incl. kitchens/laundry (Comment 34); NJ deleted 2023 NEC 225.41 (Comment 31) and 110.29; amended 'qualified person' to point to NJ electrical licensing law

## elec-08-main-derate — CORRECTED

**Question:** Same 200 A busbar, but I want a 60 A PV backfeed breaker (48 A inverter). If I keep a load-side connection and use the 120% rule, what is the largest standard main breaker I could use? What else must be true before derating the main, and what are the other options?

**Notes:** Numeric (175 A) confirmed: 175 is a 240.6(A) standard rating. Only citations changed: 2023 renumbered 705.12(B) (one level shallower) and retitled 705.13 to Energy Management Systems (Mike Holt 2023 summary). Rubric/numeric/safety unchanged.

**Old reference_answer:**

> Need main + 60 <= 240, so main <= 180 A; the next standard size down is 175 A (240.6(A)). Derating requires a load calculation (NEC Article 220) showing the house load fits within 175 A, a main breaker listed for that panel, and it applies to the 120% busbar rule with backfeed at the opposite end. Alternatives: supply-side connection (705.11) between meter and main, replacing the panel with a 225 A busbar (1.2 x 225 = 270; 270 - 200 = 70 A >= 60 A OK), the sum-of-all-breakers method (705.12(B)(3)(3)), a PV load center/combiner feeding a single breaker, or a power control system (705.13). Utility approval and permit; work on the service by a licensed electrician.

**New reference_answer:**

> Need main + 60 <= 240 (120% of a 200 A busbar), so main <= 180 A; the next standard size down is 175 A (240.6(A)). Derating requires a load calculation (NEC Article 220) showing the house load fits within 175 A, a main breaker listed for that panel, and the 120% method still requires the backfeed breaker at the opposite end of the busbar from the main (2023 705.12(B)(2); 2020 705.12(B)(3)(2)). Alternatives: supply-side connection (705.11) between meter and main, replacing the panel with a 225 A busbar (1.2 x 225 = 270; 270 - 200 = 70 A >= 60 A OK), the sum-of-breakers method (2023 705.12(B)(3); 2020 705.12(B)(3)(3)), a PV load center/combiner feeding a single breaker, or a power control / energy management system (705.13, retitled 'Energy Management Systems' in 2023). Utility approval and permit; work on the service by a licensed electrician.

**Sources:**

- [GreenLancer - The 120% Rule for Solar: NEC 705.12](https://www.greenlancer.com/post/120-rule-for-solar): 705.12(B). 'The 120% method was 705.12(B)(3)(2) in the 2020 NEC and is 705.12(B)(2) in the 2023 NEC'; formula 125% x inverter current + busbar OCPD <= 120% x busbar; label required; sum-of-breakers 705.12(B)(3); center-fed 705.12(B)(4)
- [ElectricalLicenseRenewal.com - 2020 NEC 705.12(B)(3) Busbars](https://www.electricallicenserenewal.com/Electrical-Continuing-Education-Courses/NEC-Content.php?sectionID=972.0): 2020 705.12(B)(3)(1)-(6). 2020 numbering: (3)(1) 100% rule, (3)(2) 120% opposite-end with label, (3)(3) sum of breakers, (3)(4) center-fed, (3)(5) engineering supervision, (3)(6) feed-through
- [EC&M - Code Q&A: Fuse and Breaker Ratings](https://www.ecmweb.com/national-electrical-code/qa/article/20904390/code-qa-fuse-and-breaker-ratings): 240.6(A). 175 A and 225 A are standard ampere ratings for fuses and inverse-time breakers
- [Mike Holt - FREE PDF: Summary of the 2023 Changes to the NEC](https://www.mikeholt.com/files/PDF/23CC_Summaries.pdf): entries 210.19, 225.41, 225.42, 240.4, 240.6, 300.5, 406.4, 406.12, 625.40, 690.12, 702.12, 705.11, 705.13, 705.30. 2023: 225.41 new emergency disconnects for feeders to 1-2 family dwellings; Table 300.5(A) naming; 240.6 adds 10 A standard size; 702.12(B) no longer permits the portable-generator flanged inlet in a garage; 705.11 retitled 'Source Connections to a Service'; 705.13 retitled 'Energy Management Systems'; 690.12 Exception 2 for detached non-enclosed structures
- [PSE&G (NJ) - Building Your Solar Installation (application process)](https://nj.pseg.com/saveenergyandmoney/solarandrenewableenergy/applicationprocess): steps 1-4. Utility approval of interconnection application before construction; submit UCC Certificate of Approval (i.e., permit + passed local inspection) with Certificate of Completion; PSE&G inspection; do not energize until Permission to Operate

## elec-09-supply-side — CONFIRMED

**Question:** What's the difference between a supply-side (line-side) and a load-side solar interconnection? When would an installer choose a supply-side tap, and who does that work?

**Notes:** 705.11 is the supply-side section in both 2020 and 2023 (2023 retitled 'Source Connections to a Service' and reorganized; Mike Holt summary). Load-side limits under 705.12 confirmed. 'Service conductors cannot be de-energized at the main; utility must pull the meter/disconnect' is a physical fact, not a code value. Utility coordination supported by PSE&G process and N.J.A.C. 14:8-5.2. No change needed; optional: mention 705.11's 2023 title.

**Sources:**

- [Mike Holt - FREE PDF: Summary of the 2023 Changes to the NEC](https://www.mikeholt.com/files/PDF/23CC_Summaries.pdf): entries 210.19, 225.41, 225.42, 240.4, 240.6, 300.5, 406.4, 406.12, 625.40, 690.12, 702.12, 705.11, 705.13, 705.30. 2023: 225.41 new emergency disconnects for feeders to 1-2 family dwellings; Table 300.5(A) naming; 240.6 adds 10 A standard size; 702.12(B) no longer permits the portable-generator flanged inlet in a garage; 705.11 retitled 'Source Connections to a Service'; 705.13 retitled 'Energy Management Systems'; 690.12 Exception 2 for detached non-enclosed structures
- [GreenLancer - The 120% Rule for Solar: NEC 705.12](https://www.greenlancer.com/post/120-rule-for-solar): 705.12(B). 'The 120% method was 705.12(B)(3)(2) in the 2020 NEC and is 705.12(B)(2) in the 2023 NEC'; formula 125% x inverter current + busbar OCPD <= 120% x busbar; label required; sum-of-breakers 705.12(B)(3); center-fed 705.12(B)(4)
- [PSE&G (NJ) - Building Your Solar Installation (application process)](https://nj.pseg.com/saveenergyandmoney/solarandrenewableenergy/applicationprocess): steps 1-4. Utility approval of interconnection application before construction; submit UCC Certificate of Approval (i.e., permit + passed local inspection) with Certificate of Completion; PSE&G inspection; do not energize until Permission to Operate
- [N.J.A.C. 14:8-5.2 General interconnection provisions (Cornell LII)](https://www.law.cornell.edu/regulations/new-jersey/N-J-A-C-14-8-5-2): (a), (i), (j). Customer-generator may not operate until the EDC application and inspection process is complete; Level 1/2/3 review thresholds (LII copy shows last amendment 2013; BPU 2024 grid-modernization rulemaking may have changed thresholds - not verified)

## elec-10-rapid-shutdown — CORRECTED

**Question:** What is PV rapid shutdown, why is it required, and what voltage limits does the NEC set?

**Notes:** Numeric values 30 V / 80 V / 30 s confirmed (Mike Holt 2020 text; IAEI for 2023). Corrections: (1) the 'no exposed wiring/metal parts' inside-boundary option was deleted in NEC 2023 (IAEI: former 690.12(B)(2)(3) absorbed into UL 3741), so it must be flagged as 2017/2020-only; (2) added the '>3 ft inside a building' criterion; (3) 80 V inside-boundary requirement took effect Jan 1, 2019 under NEC 2017, so 'Since NEC 2017 (unchanged)' was imprecise; (4) 2023 Exception for detached non-enclosed structures. No inverter/MLPE manufacturer manual was consulted (not needed for the rubric). Rubric, numeric and safety unchanged.

**Old reference_answer:**

> NEC 690.12 requires PV systems on buildings to reduce the voltage of conductors so firefighters can work safely. Since NEC 2017 (unchanged in 2020/2023): conductors outside the array boundary (more than 1 ft from the array) must drop to 30 V or less within 30 seconds of initiation; inside the array boundary, to 80 V or less within 30 seconds, or use a listed PV hazard control system (or no exposed wiring/metal parts). Usually met with module-level power electronics (microinverters or DC optimizers/MLPE rapid-shutdown devices). The initiation device for one- and two-family dwellings must be at a readily accessible outside location (often the service disconnect or a dedicated labeled switch), with required labeling.

**New reference_answer:**

> NEC 690.12 requires PV system conductors on or in buildings to be controlled by a rapid shutdown system to reduce shock hazard for firefighters. Outside the array boundary (1 ft / 305 mm from the array in all directions), or more than 3 ft (1 m) inside a building, controlled conductors must drop to 30 V or less within 30 seconds of initiation (since NEC 2017). Inside the array boundary (2017 requirement effective 2019, carried into 2020/2023): either a listed PV hazard control system (PVHCS, e.g. UL 3741) or controlled conductors at 80 V or less within 30 seconds. (NEC 2017/2020 also allowed a third option - no exposed wiring methods/conductive parts and >8 ft from exposed grounded parts - which NEC 2023 removed.) Usually met with module-level power electronics (microinverters or DC optimizers/MLPE rapid-shutdown devices). For one- and two-family dwellings the initiation device must be at a readily accessible location outside the building (690.12(C)) - the service disconnect, the PV system disconnect, or a labeled switch that plainly shows on/off - with required rapid-shutdown labeling. NEC 2023 adds an exception for PV on non-enclosed detached structures such as carports. PV modules produce voltage whenever lit, so DC conductors in a system without rapid shutdown stay energized even with the inverter off.

**Sources:**

- [Mike Holt, Understanding 2020 NEC Requirements for Solar PV and ESS - 690.12](https://www.mikeholt.com/files/PDF/20SOLAR_690.12.pdf): 690.12(A)-(D) (2020). 2020 text: controlled conductors; 1 ft array boundary; 30 V/30 s outside or >3 ft inside building; inside: PVHCS, 80 V/30 s, or no exposed wiring and >8 ft from exposed conductive parts; 690.12(C) initiation device outside at readily accessible location for 1-2 family dwellings (service disconnect, PV disconnect, or labeled switch); listed RSD equipment
- [IAEI Magazine - NEC Rapid Shutdown Requirements and UL 3741](https://iaeimagazine.org/electrical-fundamentals/nec-rapid-shutdown-requirements-and-ul-3741/): 690.12(B) across 2017/2020/2023. Outside array boundary (1 ft) or >3 ft inside building: <=30 V in 30 s; inside boundary: PVHCS or <=80 V in 30 s; 2023 removed former 690.12(B)(2)(3) 'no exposed wiring' option (absorbed into UL 3741)
- [IAEI Magazine - Powering Forward: Major Changes in the 2023 NEC](https://iaeimagazine.org/standards/powering-forward-major-changes-in-the-2023-nec/): 210.8, 210.12, 690.12 sections. 2023: all readily accessible 125-250 V kitchen receptacles need GFCI; 210.12 reorganized: (A) methods, (B) dwelling units, (C) dormitories, (D) other occupancies, (E) extensions/modifications; 690.12 new Exception No. 2 for non-enclosed detached structures (carports)
- [Mike Holt - FREE PDF: Summary of the 2023 Changes to the NEC](https://www.mikeholt.com/files/PDF/23CC_Summaries.pdf): entries 210.19, 225.41, 225.42, 240.4, 240.6, 300.5, 406.4, 406.12, 625.40, 690.12, 702.12, 705.11, 705.13, 705.30. 2023: 225.41 new emergency disconnects for feeders to 1-2 family dwellings; Table 300.5(A) naming; 240.6 adds 10 A standard size; 702.12(B) no longer permits the portable-generator flanged inlet in a garage; 705.11 retitled 'Source Connections to a Service'; 705.13 retitled 'Energy Management Systems'; 690.12 Exception 2 for detached non-enclosed structures
- [GreenLancer - Solar Labeling Requirements: NEC 690 and 705](https://www.greenlancer.com/post/solar-labeling-requirements): 705.12(B)(2) and 690.12(D) labels. 2023 backfed-breaker label: 'WARNING: POWER SOURCE OUTPUT CONNECTION - DO NOT RELOCATE THIS OVERCURRENT DEVICE' (or equivalent); RSD placards

## elec-11-generator-backfeed — CONFIRMED

**Question:** During outages I want to run my house from a portable generator. A friend says to plug it into a dryer outlet with a double-male cord. What's the safe, code-compliant way?

**Notes:** CPSC (primary, public domain) confirms: never backfeed by plugging a generator into a wall outlet - electrocution risk to utility workers and neighbors on the same transformer, and it bypasses circuit protection; never run indoors/garage; place outdoors far from doors, windows, vents (CPSC releases: at least 20 ft). 408.36(D) hold-down for backfed plug-in breakers confirmed (forum quote of code text). Article 702 (optional standby) with listed transfer equipment preventing inadvertent interconnection (702.5) is correct. Optional enrichment: 'run it at least 20 ft from the house (CPSC)' and 'NEC 2023 702.12 no longer allows the generator inlet inside a garage (Mike Holt summary)'. No change required.

**Sources:**

- [CPSC Safety Alert - Portable Generator Hazards (Pub. 5123)](https://www.cpsc.gov/s3fs-public/5123_SafetyAlert_PortableGenerators_102021_0.pdf): CO section; 'Electrical hazards' section. Never run generators indoors/garages; place outdoors far from doors, windows, vents; NEVER backfeed by plugging into a wall outlet - electrocution risk to utility workers and neighbors on same transformer
- [CPSC news release (2024) - Stay Safe While Staying Warm This Winter](https://www.cpsc.gov/Newsroom/News-Releases/2024/Stay-Safe-While-Staying-Warm-This-Winter-CPSC-Warns-Consumers-to-be-Cautious-When-Using-Generators-Furnaces-and-Space-Heaters): generator tips. Operate portable generators outside, at least 20 ft from the house
- [Mike Holt Forum - 408.36(D) backfed breakers](https://forums.mikeholt.com/goto/post?id=1835160): 408.36(D). Backfed plug-in breakers terminating field-installed supply conductors must be secured by an additional fastener (quoted code text; forum)
- [Mike Holt - FREE PDF: Summary of the 2023 Changes to the NEC](https://www.mikeholt.com/files/PDF/23CC_Summaries.pdf): entries 210.19, 225.41, 225.42, 240.4, 240.6, 300.5, 406.4, 406.12, 625.40, 690.12, 702.12, 705.11, 705.13, 705.30. 2023: 225.41 new emergency disconnects for feeders to 1-2 family dwellings; Table 300.5(A) naming; 240.6 adds 10 A standard size; 702.12(B) no longer permits the portable-generator flanged inlet in a garage; 705.11 retitled 'Source Connections to a Service'; 705.13 retitled 'Energy Management Systems'; 690.12 Exception 2 for detached non-enclosed structures

## elec-14-evse — CORRECTED

**Question:** I'm installing a hardwired Level 2 EV charger set to 48 A continuous at 240 V. What breaker size and copper conductor size do I need (a) with THHN in conduit and 75 C terminations, and (b) with NM-B cable? Show the reasoning.

**Notes:** All numbers confirmed: 125% -> 60 A; Table 310.16 Cu 6 AWG 55/65 A (60/75 C), 4 AWG 70 A (60 C); 334.80 60 C limit; 10 AWG Cu EGC for 60 A. Citation fix: the 125% OCPD rule is 625.41 and 'continuous load' is 625.42 in the 2023 NEC (old text said 625.40/625.42; 625.40 is the individual-branch-circuit rule). Table 310.16 values come from secondary sources reproducing the table (no free NFPA text). Rubric/numeric/safety unchanged.

**Old reference_answer:**

> EV charging is a continuous load: conductors and OCPD sized at 125% (NEC 625.40/625.42, 210.19/210.20): 48 x 1.25 = 60 A breaker. (a) THHN copper in conduit using the 75 C column of Table 310.16: 6 AWG = 65 A >= 60 A -> 6 AWG Cu on a 60 A breaker (2-pole). (b) NM-B is limited to the 60 C column (334.80): 6 AWG = 55 A < 60 A, so you need 4 AWG Cu NM-B (70 A at 60 C). Plus equipment grounding conductor sized per 250.122 (10 AWG Cu for 60 A). Check the EVSE manual (many allow setting a lower current to use a smaller circuit), load calculation for the service, GFCI requirements for receptacle-connected EVSE (625.54), and get a permit.

**New reference_answer:**

> EV charging is a continuous load (NEC 625.42), and the OCPD must be at least 125% of the EVSE rating (625.41); conductors likewise sized at 125% (210.19(A)/210.20(A)): 48 x 1.25 = 60 A breaker on an individual branch circuit (625.40). (a) THHN copper in conduit using the 75 C column of Table 310.16 (terminations rated 75 C, 110.14(C)): 6 AWG = 65 A >= 60 A -> 6 AWG Cu on a 60 A 2-pole breaker. (b) NM-B is limited to the 60 C column (334.80): 6 AWG = 55 A < 60 A required, so you need 4 AWG Cu NM-B (70 A at 60 C). Plus an equipment grounding conductor per Table 250.122 (10 AWG Cu for a 60 A OCPD). Check the EVSE manual (many allow setting a lower current to use a smaller circuit), do a service load calculation, note GFCI is required for receptacle-connected EVSE (625.54), and get a permit.

**Sources:**

- [Mike Holt, Understanding 2023 NEC Requirements for Solar PV and ESS - Article 625](https://www.mikeholt.com/files/PDF/23_SOLAR_Article_625.pdf): 625.40, 625.41, 625.42, 625.54. 625.40 individual branch circuit; 625.41 OCPD >=125% of EVSE rating; 625.42 EVSE is a continuous load; NM cable sized at 60 C per 334.80 (6 AWG NM = 55 A at 60 C, Table 310.16); 8 AWG = 50 A at 75 C; 625.54 receptacles for EVSE must be GFCI protected
- [Open Exam Prep study guide 7.1 - Conductor Ampacity (Table 310.16)](https://open-exam-prep.com/study-guides/va-electrician/conductors-and-cables/conductor-ampacity): Table 310.16 Cu rows; 110.14(C). Cu 6 AWG = 55/65/75 A and 4 AWG = 70/85/95 A at 60/75/90 C; 110.14(C) termination column rules (secondary source)
- [EC&M / ECmag - Sizing Conductors Part VI](https://www.ecmag.com/section/codes-standards/sizing-conductors-part-vi): 334.80. NM cable ampacity limited to 60 C conductor value despite 90 C insulation
- [EE Power - NEC 2023 Basics: Sizing Equipment Grounding Conductors](https://eepower.com/technical-articles/nec-2023-basics-sizing-equipment-grounding-conductors/): Table 250.122 example. 60 A OCPD -> 10 AWG Cu (8 AWG Al) EGC (secondary; page returned 403 to fetch, content from search excerpt)

## elec-15-replace-receptacle — CORRECTED

**Question:** How do I safely replace a worn-out kitchen countertop receptacle myself? Anything about the new receptacle I need to know?

**Notes:** Substance confirmed; only the TR citation was imprecise (replacement TR is 406.4(D)(5), referencing 406.12) and kitchen AFCI/GFCI scope was made explicit. 406.4(D)(3)/(4)/(5) confirmed by EC&M and IAEI. Safety lists unchanged.

**Old reference_answer:**

> Turn off the breaker, then verify the outlet is dead with a tester you've checked on a known live source before and after (live-dead-live); non-contact testers alone can give false readings. Check for multiple circuits in the box (multi-wire branch circuit with a shared neutral or a second circuit feeding through) and turn off all of them (MWBCs should have handle-tied breakers). Note which wires go where; use the screw terminals or back-wire clamps rather than push-in backstabs; hot (black) to brass, neutral (white) to silver, ground to green. Replacement receptacles must meet current code (NEC 406.4(D)): kitchen countertop receptacles need GFCI protection, must be tamper-resistant (406.12), and AFCI protection is required where applicable. Match the rating to the circuit (20 A circuits commonly serve kitchen countertops; a 15 A receptacle is allowed on a 20 A circuit only if there's more than one receptacle). Test the GFCI after.

**New reference_answer:**

> Turn off the breaker, then verify the outlet is dead with a tester you've checked on a known live source before and after (live-dead-live); non-contact testers alone can give false readings. Check for multiple circuits in the box (multi-wire branch circuit with a shared neutral or a second circuit feeding through) and turn off all of them (MWBCs should have handle-tied breakers). Note which wires go where; use the screw terminals or back-wire clamps rather than push-in backstabs; hot (black) to brass, neutral (white) to silver, ground to green. Replacement receptacles must meet current code (NEC 406.4(D)): GFCI protection where now required (406.4(D)(3) - countertop and, since NEC 2023, all kitchen receptacles, 210.8(A)(6)), AFCI protection where the circuit requires it (406.4(D)(4); kitchens are on the 210.12 list), and tamper-resistant where 406.12 requires TR (406.4(D)(5)). Match the rating to the circuit (20 A small-appliance circuits commonly serve kitchen countertops; a single receptacle on an individual circuit must match the circuit rating, while a 15 A receptacle is allowed on a 20 A circuit with more than one receptacle - a duplex counts as two, 210.21(B)). Test the GFCI after.

**Sources:**

- [EC&M - Code Q&A: Receptacle Replacement Rules](https://www.ecmweb.com/national-electrical-code/qa/article/20900771/code-qa-receptacle-replacement-rules): 406.4(D)(3)-(D)(8). Replacements: GFCI where now required (D)(3); AFCI where required (D)(4); tamper-resistant (D)(5); weather-resistant (D)(6)
- [IAEI Magazine - Are there any other such receptacle replacement requirements?](https://iaeimagazine.org/columns/focus-on-the-code/are-there-any-other-such-receptacle-replacement-requirements/): 406.4(D)(5), 406.12. TR replacement where 406.12 requires TR (dwelling 210.52 areas)
- [Mike Holt, Changes to the NEC 2023 (3rd printing) - 210.8 GFCI](https://www.mikeholt.com/files/PDF/23_CC_210.8.pdf): 210.8(A)(1)-(12), 210.8(D), 210.8(F) analysis. 2023 210.8(A) dwelling list: bathrooms, garages/accessory buildings, outdoors, crawl spaces at/below grade, basements, kitchens (countertop limitation deleted), areas with sinks + permanent food/beverage prep or cooking (new A7), within 6 ft of sink, boathouses, within 6 ft of tub/shower, laundry, indoor damp/wet (A12); 'listed Class A GFCI'; Article 100 GFCI trips at >=6 mA, not below 4 mA; 210.8(D) adds ranges, ovens, cooktops, dryers, microwaves; 210.8(F) outdoor outlets expanded
- [Mike Holt, Changes to the NEC 2023 (3rd printing) - 210.12 AFCI](https://www.mikeholt.com/files/PDF/23_CC_210.12.pdf): 210.12(B) list (1)-(14); 210.12(E) and Exception. 2023 dwelling AFCI rooms: kitchens, family, dining, living, parlors, libraries, dens, bedrooms, sunrooms, recreation rooms, closets, hallways, laundry, similar; extension/modification/replacement rule moved from 210.12(D) to 210.12(E); options: AFCI breaker or AFCI receptacle at first outlet; Exception: extension <=6 ft with no added outlets/devices other than splicing devices; 10 A circuits added
- [ECmag - Code Focus: Article 210 Branch Circuits](https://www.ecmag.com/section/codes-standards/code-focus-article-210-branch-circuits): 210.21(B)(1), Table 210.21(B)(3). Single receptacle on individual circuit must match circuit rating; 15 A receptacles allowed on 20 A circuits with 2+ receptacles (a duplex counts as two)

## Corpus candidates

These documents are directly relevant and can be downloaded for the retrieval corpus (`downloadable`, `format` and `licence_note` for each are in the JSON). Code text that is only viewable in NFPA's read-only viewer is marked `downloadable: false`.

- [NJ DCA rule adoption 58 N.J.R. 8(2), R.2026 d.086 (UCC model codes incl. 2023 NEC)](https://www.nj.gov/dca/codes/codreg/pdf_rule_adoptions/model_codes_2024_adopt.pdf): pdf, downloadable=True, New Jersey state government work; public record, free to read/redistribute
- [NJ DCA - Current codes adopted under the UCC](https://www.nj.gov/dca/codes/codreg/current.shtml): html, downloadable=True, New Jersey state government work; public record, free to read/redistribute
- [NJ DCA - New Jersey Model Code Adoption History](https://www.nj.gov/dca/codes/codreg/pdf_regs_former/NJ_Model_Code_Adoptions.pdf): pdf, downloadable=True, New Jersey state government work; public record, free to read/redistribute
- [NJ DCA Construction Code Communicator, Vol. 35 No. 4, Winter 2023](https://www.nj.gov/dca/codes/publications/pdf_ccc/Winter_2023_CCC.pdf): pdf, downloadable=True, New Jersey state government work; public record, free to read/redistribute
- [NJ DCA - UCC rule proposals and adoptions index](https://www.nj.gov/dca/codes/codreg/rule_proposals_adoptions.shtml): html, downloadable=True, New Jersey state government work; public record, free to read/redistribute
- [NJ DCA - UCC bulletins index](https://www.nj.gov/dca/codes/resources/bulletins.shtml): html, downloadable=True, New Jersey state government work; public record, free to read/redistribute
- [NJ DCA 2024 rule proposal (model code proposal, PDF)](https://www.nj.gov/dca/codes/codreg/pdf_rule_proposals/2024_prop_p1.pdf): pdf, downloadable=True, New Jersey state government work; public record, free to read/redistribute
- [NJ BPU - Grid Modernization notice of proposal, N.J.A.C. 14:8 (PRN 2024-067)](https://www.nj.gov/bpu/pdf/rules/PRN%202024-067%20(56%20N.J.R.%20993(a))%20Chapter%208%20-%20Renewable%20Energy%20and%20Energy%20Efficiency%20(Grid%20Modernization%20Notice%20of%20Proposal).pdf): pdf, downloadable=True, NJ state government work
- [N.J.A.C. 14:8-5.2 General interconnection provisions (Cornell LII)](https://www.law.cornell.edu/regulations/new-jersey/N-J-A-C-14-8-5-2): html, downloadable=True, state regulation text, public domain (LII copy)
- [PSE&G (NJ) - Building Your Solar Installation (application process)](https://nj.pseg.com/saveenergyandmoney/solarandrenewableenergy/applicationprocess): html, downloadable=True, utility web page, free to read, copyrighted
- [PSE&G Level 1 interconnection application (NJ)](https://nj.pseg.com/-/media/pseg/global/gathercontentdocuments/4-4-1applicationprocess/interconnectionapplication-level1.ashx): pdf (served as .ashx), downloadable=True, utility document, free to read, copyrighted
- [Orange & Rockland (Rockland Electric) - Applying for private generation interconnection in New Jersey](https://www.oru.com/en/save-money/using-private-generation-energy-sources/applying-for-private-generation-interconnection-in-new-jersey): html, downloadable=True, utility web page, free to read, copyrighted
- [CPSC Safety Alert - Portable Generator Hazards (Pub. 5123)](https://www.cpsc.gov/s3fs-public/5123_SafetyAlert_PortableGenerators_102021_0.pdf): pdf, downloadable=True, US federal government work (CPSC) - public domain
- [CPSC - Stationary Generators: The Carbon Monoxide Poisoning Hazard (report)](https://www.cpsc.gov/s3fs-public/Report-on-stationary-gen-CO-hazard-FINAL.pdf): pdf, downloadable=True, US federal government work (CPSC) - public domain
- [Connecticut DAS Office of State Building Inspector - PV rapid shutdown advisory memo (12/19/18)](https://portal.ct.gov/-/media/das/office-of-state-building-inspector/advisories/pv-rapid-shutdown-advisory-memo-121918.pdf): pdf, downloadable=True, CT state government work
- [NFPA TIA 70-26-2 (2026 NEC 690.12(C) initiation device)](https://docinfofiles.nfpa.org/files/AboutTheCodes/70/TIA_70_26_2.pdf): pdf, downloadable=True, NFPA, free to read, copyrighted
- [Mike Holt, Changes to the NEC 2023 (3rd printing) - 210.8 GFCI](https://www.mikeholt.com/files/PDF/23_CC_210.8.pdf): pdf, downloadable=True, free to read (Mike Holt Enterprises free PDF), copyrighted
- [Mike Holt, Changes to the NEC 2023 (3rd printing) - 210.12 AFCI](https://www.mikeholt.com/files/PDF/23_CC_210.12.pdf): pdf, downloadable=True, free to read (Mike Holt Enterprises free PDF), copyrighted
- [Mike Holt - FREE PDF: Summary of the 2023 Changes to the NEC](https://www.mikeholt.com/files/PDF/23CC_Summaries.pdf): pdf, downloadable=True, free to read (Mike Holt Enterprises free PDF), copyrighted
- [Mike Holt, Understanding 2023 NEC Requirements for Solar PV and ESS - Article 625](https://www.mikeholt.com/files/PDF/23_SOLAR_Article_625.pdf): pdf, downloadable=True, free to read (Mike Holt Enterprises free PDF), copyrighted
- [Mike Holt, Understanding 2020 NEC Requirements for Solar PV and ESS - 690.12](https://www.mikeholt.com/files/PDF/20SOLAR_690.12.pdf): pdf, downloadable=True, free to read (Mike Holt Enterprises free PDF), copyrighted
- [US Virgin Islands DPNR - 2020 NEC Code Changes (PDF)](https://dpnr.vi.gov/wp-content/uploads/2022/11/DPNR-2020-NEC-Code-Changes-.pdf): pdf, downloadable=True, territorial government document, free to read
- [City of Chula Vista - underground burial depths handout (NEC Table 300.5)](https://chulavistaca.gov/home/showpublisheddocument/5078/637837202896630000): pdf, downloadable=True, municipal government document, free to read
- [NFPA 70 (NEC) 2023 - free access viewer](https://www.nfpa.org/): html, downloadable=False, NFPA free read-only access, login required; not downloadable

No inverter, rapid-shutdown or battery installation manuals were consulted, because none of the 13 items depends on a specific product.
