# Construction items: check against primary sources

Reviewed 2026-10-24. Scope: the 7 safety-graded items in `items/construction.json` (owner_review `needs_fix`).
The exact replacement text, with every source's URL, format and licence, is in
[`construction-verified.json`](construction-verified.json). `items/*.json` was not edited.

**How it was checked.** Code text came from the UpCodes viewer of the **New Jersey editions** of the IRC (2021 and
2024). codes.iccsafe.org returned 403 or JS-only pages to automated fetches, but the NJ text uses the same
model-code wording. Every number was recomputed. Manufacturer claims were checked against Simpson Strong-Tie's
own engineering blogs. Secondary sources are labelled as such.

## Which code NJ enforces

- **In force: 2024 IRC, New Jersey edition** (N.J.A.C. 5:23-3.21), **effective 2026-08-17**. Source: DCA notice of
  adoption, 58 N.J.R. 8(2) ([PDF](https://www.nj.gov/dca/codes/codreg/pdf_rule_adoptions/model_codes_2024_adopt.pdf)).
  It replaces the 2021 IRC NJ edition.
- **Grace period:** six months after adoption, during which applicants may still use the 2021 NJ edition. The DCA
  notice confirms the six-month period. The end date of about 2027-02-17 comes from secondary sources (ICC-NTA,
  Ryebread).
- **Ground snow:** NJ Table R301.2 (2021 and 2024) says "see Bulletin 19-1", which gives site-specific values
  from the ATC/ASCE hazard tools ([PDF](https://www.nj.gov/dca/codes/publications/pdf_bulletins/b_19_1.pdf)). None
  of the 7 items needs a snow number.
- **Effect on these items:** none of them needs a rewrite. Every section and table they use is the same in both NJ
  editions:
  - Table values compared number by number: R602.7(1)/(2), R507.9.1.3(1), R802.5.2(2).
  - Text compared: R502.8.1, R507.8/R507.9, R802.3, R802.4.6, R802.5.2.

  Suggested `code_edition`: "IRC 2021 (identical in IRC 2024 NJ ed., in force in NJ since 2026-08-17)".

## Verdicts

| Item | Verdict | Main source |
|---|---|---|
| constr-02-girder | CONFIRMED | Statics; IRC R502.5 + Table R602.7(2); R403.1.1 |
| constr-05-widen-opening | CORRECTED | IRC Table R602.7(2) (interior walls have no snow column); N.J.A.C. 5:23-2.7 |
| constr-09-hanger-fasteners | CORRECTED | IRC R317.3.1; Simpson SE blog ("only SD screws") |
| constr-12-rafter-thrust | CORRECTED | IRC R802.3, R802.5.2, Table R802.5.2(2), R802.4.6 |
| constr-13-deck-ledger | CORRECTED | IRC R507.8, R507.9 and its tables; AWC DCA 6 |
| constr-14-point-load | CONFIRMED | Statics; IRC R301.1.3, R602.7.2 |
| constr-15-notch-bore | CONFIRMED | IRC R502.8.1, R502.8.2 |

All safety `must_include` and `dangerous` lists stay as they are. Each one is supported, or is trade practice and
marked as such. Unsafe structural answers remain automatic fails.

---

### constr-02-girder: CONFIRMED

- **Numbers recomputed:**
  - tributary width 12 ft
  - w = 50 × 12 = 600 plf
  - 6000 lb per 10 ft span, 3000 lb to each end
  - interior post 6000 lb with simple spans; 10wL/8 = 7500 lb if the girder is continuous over two equal spans
- **Optional additions** (code hooks the answer could earn credit for):
  - **Girder size.** R502.5 sends dimension-lumber girders to Table R602.7(2). Under "one floor only" at a 24 ft
    building width, 3-2x12 spans 9-6 and 4-2x12 spans 11-0. A 10 ft span therefore needs 4-2x12 or an engineered
    beam.
  - **Footing.** R403.1.1 sizes column footings from tributary load and soil pressure (Table R401.4.1: 2,000 psf
    presumptive for clay; below 1,500 psf a soils investigation is required). Example: 6000 / 2000 = 3 sq ft.
  - **Bearing and connections.** R502.6 bearing; R502.9 positive post-to-beam connection.
- **Note:** 1.25wL holds for two equal continuous spans. With three or more spans the first interior reaction is
  about 1.1wL, so "about 1.25wL" is a safe upper bound. The AWC DA6 figures are images, so this was derived by
  statics.

### constr-05-widen-opening: CORRECTED

- **Old:** "size from IRC Tables R602.7(1)/(2) based on building width, ground snow load, and what it supports".
- **Problem:** ground snow load is a column only in the exterior-wall table, R602.7(1). The interior-wall table,
  **R602.7(2)**, is entered by building width and by "one floor only" or "two floors". It has no snow or roof case,
  so an interior wall that also carries roof load, or a point load, is outside the table and needs engineering
  (R301.1.3).
- **New text adds:**
  - Example sizes at 24 ft building width:
    - one floor: 2-2x10 (6-6, 2 jacks) or 3-2x10 (8-1, 1 jack)
    - two floors: 3-2x12 (6-5, 2 jacks) or 4-2x10 (6-4, 2 jacks)
  - Multiply spans by 0.70 when cripples bear on a header whose top is not braced.
  - R602.7.5: jack studs plus an end-nailed full-height stud at each end.
  - R301.1: a complete load path to the foundation.
  - NJ permit basis: N.J.A.C. 5:23-2.7(b)1-2. Cutting a loadbearing wall is not ordinary maintenance.
- **Rubric point 3** now reads "size header from IRC Table R602.7(2) for interior bearing walls (building width,
  floors supported) or an engineered LVL/beam".
- **Unverifiable as code:** temporary shoring. It is trade practice (This Old House, a secondary source) and no IRC
  section requires it. The safety point stays.

### constr-09-hanger-fasteners: CORRECTED

- **Kept:**
  - No drywall screws or generic deck screws.
  - Use the manufacturer-listed fasteners: 10d/16d common, 10d×1-1/2 where the model's table lists them, or SD
    connector screws.
  - Treated lumber needs corrosion-resistant hardware.
- **Sources:**
  - Simpson, "How to Pick a Connector Series" (2016): "specify and use only SD screws. Other types of screws shall
    not be substituted"; nails and SD screws must not be mixed in one connector.
  - Simpson blogs (2018, 2024, 2025):
    - Galvanic matching: HDG nails with ZMAX/HDG connectors, stainless with stainless.
    - Double-shear hangers need fasteners at least 2-1/2 in long.
    - 10d×1-1/2 nails underperform on 1 in OSB and 1-1/4 in LVL rims.
  - IRC R317.3.1: fasteners in treated wood must be HDG, stainless, silicon bronze or copper. Connector coating
    follows the maker's recommendation, or at least **G185** if the maker gives none.
- **Removed:**
  - "triangle/diamond holes for max load", which depends on the hanger model. Now: fill the holes the instructions
    require.
  - "standard G90 corrodes quickly", which is not sourced. Now: G90 is not acceptable in treated wood unless the
    maker allows it, per the IRC default.
- **Unverifiable:** the Simpson FAQ wording "drywall or deck screws are not a substitute" was seen only as a
  reproduction on retail sites. Simpson's US corrosion table is an image.

### constr-12-rafter-thrust: CORRECTED

- **Old:** ridge beam "sized by an engineer/tables".
- **New:** the ridge beam is engineered. The IRC has no ridge-beam table, and R802.3 requires design to accepted
  engineering practice, supported at each end by a wall or column.
- **Added from R802.5.2:**
  - Ceiling joists act as ties only in the bottom third of the rafter height. Higher than that, the ridge must be
    designed as a beam.
  - Rafter ties are at least 2x4 at 24 in o.c. (R802.5.2.2).
  - Heel-joint nailing rises by Table R802.5.2(2), from 1.11 up to 1.5 at H_C/H_R = 1/3. Above 1/3 the connections
    must be engineered.
  - Collar ties are at least 1x4 at 4 ft o.c. in the upper third, or ridge straps (R802.4.6).
- **Kept:** collar ties don't replace rafter ties. The "uplift/ridge separation" purpose is commentary; the code
  itself doesn't state why collar ties are used.

### constr-13-deck-ledger: CORRECTED (section numbers verified; `needs_owner_review` can be removed)

- **Added R507.8:** "Such attachment shall not be accomplished by the use of toenails or nails subject to
  withdrawal". If a positive connection can't be verified at inspection, the deck must be self-supporting.
- **R507.9.1 details:**
  - Ledger at least 2x8. Band joist at least 2 in solid-sawn SPF, or at least 1 in engineered rim.
  - Not on stone or masonry veneer.
  - HDG or stainless 1/2 in lags or bolts. Example from Table R507.9.1.3(1) at 40 psf live load and a 12 ft joist
    span: lags 15 in o.c., bolts 29 in o.c.
  - Fasteners staggered; flashing per R703.4.
- **R507.9.2:** 2 hold-downs of at least 1,500 lb within 24 in of the deck ends, or 4 hold-downs of at least
  750 lb.
- **AWC DCA 6 (2015-IRC edition, the latest free one):**
  - Remove the siding before attaching the ledger.
  - No ledger on veneer, hollow masonry, cantilevered overhangs or bay windows.
  - Only the listed fasteners.
- **Changed:** "approved structural screws" now reads "evaluation-listed ledger screws (ICC-ES/DrJ)". The IRC
  table lists only lags and bolts.

### constr-14-point-load: CONFIRMED

- **Numbers recomputed:**
  - R_left = 1500 lb, R_right = 500 lb
  - M = Pab/L = 3000 ft-lb
  - at midspan: 1000/1000 lb and 4000 ft-lb
- **Code basis for "point loads need engineered sizing":** the header tables are indexed only by building width,
  snow and floors (uniform loads); R301.1.3 covers non-conforming elements; R602.7.2 says it outright for rim-board
  headers. No IRC sentence states it for dimension-lumber headers, so this is an inference. The safety point stays.

### constr-15-notch-bore: CONFIRMED

- **R502.8.1 text matches:**
  - Holes at most 1/3 depth, at least 2 in from the edges, other holes and notches.
  - Notches at most 1/6 depth, at most 1/3 depth long, not in the middle third.
  - End notches up to 1/4 depth.
  - No tension-side notches in members 4 in or thicker except at the ends.
- **R502.8.2:** engineered products only per the manufacturer or a design professional.
- **Numbers:** 3.083 / 1.542 / 2.3125 in.
- **Optional edit:** replace "engineered/approved reinforcement" with "an alternative detailed by a registered
  design professional". The IRC gives no prescriptive reinforcement.
- **Secondary source:** the 3.5 in OD of 3 in PVC (retailer spec; ASTM D1785/D2665 is paywalled).

---

## Corpus candidates (downloadable primary documents seen)

Full list with licence notes is in the JSON `corpus_candidates`. Main ones:

- **NJ DCA:**
  - 2024 adoption notice (PDF)
  - 2024 proposal part 1 (PDF)
  - grace-period explanation (PDF)
  - Bulletin 19-1 on snow, wind and seismic loads (PDF)
  - Construction Code Communicator, Spring 2023 (PDF)
- **N.J.A.C. 5:23-2.7** ordinary maintenance: Cornell LII (HTML) and a municipal PDF copy (2016 text).
- **AWC:**
  - DCA 6 deck guide, 2015-IRC edition (PDF, free)
  - DA6 beam formulas (PDF, third-party mirror; the awc.org copy was not located)
- **Simpson Strong-Tie:**
  - Installer's Pocket Guide S-C-INSTALL14 (PDF, over 10 MB, not read)
  - Wood Construction Connectors catalog (landing page only)
  - corrosion page (HTML, table is an image)
- **Ledger screw literature:** SPAX ledger bulletin (PDF) and FastenMaster LedgerLOK sell sheet (ESR-1078).
- **Not downloadable:**
  - ICC code text: codes.iccsafe.org is read-only and blocks automated access.
  - UpCodes NJ viewer: free to read, copying restricted.
