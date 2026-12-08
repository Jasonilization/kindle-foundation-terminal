# Design

The panel is charcoal and bone, with an oxide spine. Paper, medical, restricted, O5, and emergency themes change the plates and the type colour. They do not swap in a background picture and leave the layout alone.

Type:

- Public Sans for the interface
- Liberation Serif for titles and excerpts
- Liberation Mono for counts, dates, and identifiers

All three are OFL. Body text is at least 22px at the panel’s 300 ppi, which is about 5pt; primary labels are 26–36px. The status strip and the command bar are solid bone, so they survive grayscale.

E-ink rules used while drawing:

- One frame per action. Boot is a sequence of still frames, advanced by a tap.
- No looping refresh.
- Rules are 2px or heavier.
- Red is never the only signal. Classes, confidence, and alerts also use a word, a rail, or a hatch.
- A 16-level grayscale dump of the home screen is produced by `-dump` as `04-home-eink.png`.

The record plate always shows the outbound and inbound counts. The record tab repeats the first links and the first citations so the graph is on the page, not only behind a tab. Confidence is printed as DOC, EXT, or INF.

Site-██ and the personnel directory are marked fictional on the record. SCP source rows are not hidden by the clearance filter.
