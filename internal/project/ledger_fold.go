package project

import (
	"github.com/zachbornheimer/evident-output/v2/internal/record"
)

// SectionSource is one ledger section as the fold reads it.
type SectionSource struct {
	Subject      string
	Records      []record.EffectRecord
	IntendedVerb string
	// Containers is the section owner's enclosing containers, nearest first.
	Containers record.ContainerPath
	// Streamed marks a section already written at its Task's resolution: it
	// still aligns its siblings but is not written again, and never folds.
	Streamed bool
}

// effectKind is the (verb, object) an Effect section records.
type effectKind struct{ verb, object string }

// sectionClass is the counted Effect a section records, and whether it folds.
type sectionClass struct {
	kind     effectKind
	foldable bool
}

// classifySection decides one counted Effect: under a container, not already
// streamed, every record a counted Effect of one (verb, object).
func classifySection(s SectionSource) sectionClass {
	if s.Streamed || len(s.Containers) == 0 || len(s.Records) == 0 {
		return sectionClass{}
	}
	kind := effectKind{s.Records[0].Verb, s.Records[0].Object}
	for _, r := range s.Records {
		if !r.HasQty || (effectKind{r.Verb, r.Object}) != kind {
			return sectionClass{}
		}
	}
	return sectionClass{kind: kind, foldable: true}
}

// inert reports whether s says nothing, so it neither folds nor blocks one.
func (s SectionSource) inert() bool { return !s.Streamed && len(s.Records) == 0 }

// containerTally is what one container's subtree of sections holds.
type containerTally struct {
	kind     effectKind
	sections int
	// mixed is true once the subtree holds anything but foldable sections
	// of one kind.
	mixed bool
	// contributors is how many of the container's direct members hold a
	// foldable section; contributing marks that this container is already
	// counted among its own parent's.
	contributors int
	contributing bool
}

// foldKey names one folded row: a container and the Effect it counts.
type foldKey struct {
	container string
	kind      effectKind
}

// foldSurvey is what the fold learns about the ledger before laying it out.
type foldSurvey struct {
	// subtrees is what every container above a section holds.
	subtrees map[string]*containerTally
	// direct counts the foldable sections that are a container's own
	// children, per Effect.
	direct map[foldKey]int
	// members is how many direct members each container holds.
	members ContainerMembers
}

// shownSubject is one row's subject as the ledger shows it. out is its
// index in the written sections, -1 for a streamed row that only aligns.
// owner is the container the row speaks for, "" when it speaks for none;
// container is set for a folded row: the path from the container it names.
type shownSubject struct {
	text      string
	out       int
	owner     string
	container record.ContainerPath
}

// FoldEffectSections returns aligned folded sections of kind ("changed" or
// "planned"), in source order. A folded row takes the place of its first
// member and keeps one record however many items it counts. members is what
// the run's containers hold (see ContainerMembers); nil asks nothing of any
// container.
func FoldEffectSections(kind string, width int, sources []SectionSource, members ContainerMembers) []EffectSection {
	out, shown := layoutFoldedSections(kind, width, sources, members)
	setSubjectColumn(out, shown)
	return out
}

// FoldedSubjectWidth is the subject column FoldEffectSections would align
// sources to once folded, 0 when the ledger shows fewer than two rows. It is
// how a row written before Finish lines up with the sections Finish writes.
func FoldedSubjectWidth(kind string, sources []SectionSource, members ContainerMembers) int {
	_, shown := layoutFoldedSections(kind, 0, sources, members)
	return subjectColumnWidth(shown)
}

// layoutFoldedSections classifies each section once, tallies containers, then
// emits rows in source order.
func layoutFoldedSections(kind string, width int, sources []SectionSource, members ContainerMembers) ([]EffectSection, []shownSubject) {
	classes := make([]sectionClass, len(sources))
	for i := range sources {
		classes[i] = classifySection(sources[i])
	}
	return emitFolded(kind, width, sources, classes, surveyContainers(sources, classes, members))
}

// surveyContainers tallies what every container above a section holds: one
// pass, O(depth) per section.
func surveyContainers(sources []SectionSource, classes []sectionClass, members ContainerMembers) foldSurvey {
	survey := foldSurvey{subtrees: map[string]*containerTally{}, direct: map[foldKey]int{}, members: members}
	for i, src := range sources {
		if src.inert() {
			continue
		}
		class := classes[i]
		if class.foldable {
			survey.direct[foldKey{src.Containers[0].ID, class.kind}]++
		}
		path := make([]*containerTally, len(src.Containers))
		for j, c := range src.Containers {
			t, seen := survey.subtrees[c.ID]
			if !seen {
				t = &containerTally{kind: class.kind}
				survey.subtrees[c.ID] = t
			}
			t.sections++
			t.mixed = t.mixed || !class.foldable || t.kind != class.kind
			path[j] = t
		}
		if class.foldable {
			creditContribution(path)
		}
	}
	return survey
}

// creditContribution credits a foldable section to its Task's container and,
// the first time a container holds one, to that container's parent in turn.
// path is the section's containers, nearest first.
func creditContribution(path []*containerTally) {
	path[0].contributors++
	for i, t := range path {
		if t.contributing {
			return
		}
		t.contributing = true
		if i+1 < len(path) {
			path[i+1].contributors++
		}
	}
}

// everyMemberContributed reports whether all of container id's direct
// members hold a foldable section. A container the snapshot does not
// describe asks nothing.
func (v foldSurvey) everyMemberContributed(id string) bool {
	n, described := v.members[id]
	return !described || v.subtrees[id].contributors == n
}

// emitFolded writes rows in source order: join a folded row, or append the
// original. A folded row allocates a new record; quantity addition touches
// only that record.
func emitFolded(kind string, width int, sources []SectionSource, classes []sectionClass, survey foldSurvey) ([]EffectSection, []shownSubject) {
	var (
		out      []EffectSection
		foldedAt = map[foldKey]int{}
		shown    []shownSubject
	)
	for i, src := range sources {
		target, key, folded := survey.foldTarget(src, classes[i])
		if !folded {
			emitUnfolded(&out, &shown, kind, width, src)
			continue
		}
		if at, seen := foldedAt[key]; seen {
			out[at].Records[0].Quantity += effectQuantity(src.Records)
			continue
		}
		foldedAt[key] = len(out)
		shown = append(shown, shownSubject{text: target[0].Name, out: len(out), container: target, owner: target[0].ID})
		out = append(out, foldedRow(kind, width, target[0].Name, key.kind, effectQuantity(src.Records)))
	}
	qualifyDuplicateSubjects(out, shown)
	return out, shown
}

// emitUnfolded records a non-folded shown row. A streamed row aligns only
// (out is -1) and is not written again.
func emitUnfolded(out *[]EffectSection, shown *[]shownSubject, kind string, width int, src SectionSource) {
	row := shownSubject{text: src.Subject, out: -1, owner: src.ownedContainerID()}
	if !src.Streamed {
		row.out = len(*out)
		*out = append(*out, EffectSection{
			Kind: kind, Subject: src.Subject, Records: src.Records,
			IntendedVerb: src.IntendedVerb, Width: width,
		})
	}
	*shown = append(*shown, row)
}

// foldedRow builds one counted record named for the container it folds into.
func foldedRow(kind string, width int, subject string, ek effectKind, qty int64) EffectSection {
	return EffectSection{
		Kind: kind, Subject: subject, Width: width,
		Records: []record.EffectRecord{{
			Verb: ek.verb, Object: ek.object, HasQty: true, Quantity: qty,
		}},
	}
}

// ownedContainerID is the container a row speaks for: the container the
// section is the own Task of (the Task named for its Group), or "" for any
// other section.
func (s SectionSource) ownedContainerID() string {
	if len(s.Containers) > 0 && s.Subject == s.Containers[0].Name {
		return s.Containers[0].ID
	}
	return ""
}

// foldTarget chooses lift to the highest uniform container, else a fold of
// direct siblings of two or more.
func (v foldSurvey) foldTarget(src SectionSource, class sectionClass) (record.ContainerPath, foldKey, bool) {
	if !class.foldable {
		return nil, foldKey{}, false
	}
	if top, ok := v.highestUniform(src); ok {
		return top, foldKey{top[0].ID, class.kind}, true
	}
	nearest := src.Containers[0]
	if v.direct[foldKey{nearest.ID, class.kind}] >= 2 {
		return src.Containers, foldKey{nearest.ID, class.kind}, true
	}
	return nil, foldKey{}, false
}

// highestUniform returns the path from the highest container above src whose
// whole subtree is foldable with src's Effect and whose every direct member
// contributed, when it holds two or more sections. mixed stops the lift; a
// container short of a contributing member is passed over.
func (v foldSurvey) highestUniform(src SectionSource) (record.ContainerPath, bool) {
	highest := -1
	for i, c := range src.Containers {
		if v.subtrees[c.ID].mixed {
			break
		}
		if v.everyMemberContributed(c.ID) {
			highest = i
		}
	}
	if highest < 0 || v.subtrees[src.Containers[highest].ID].sections < 2 {
		return nil, false
	}
	return src.Containers[highest:], true
}

// qualifyDuplicateSubjects names a folded row by its container path when a
// row of another owner shows the same subject: two "branches" categories
// under different repos read "alpha › branches" and "beta › branches". Rows
// of one container share a subject knowingly. A root container's path adds
// nothing, so its row keeps its bare name.
func qualifyDuplicateSubjects(out []EffectSection, shown []shownSubject) {
	firstOwner := map[string]string{}
	duplicated := map[string]bool{}
	for _, s := range shown {
		prior, seen := firstOwner[s.text]
		if !seen {
			firstOwner[s.text] = s.owner
			continue
		}
		if s.owner == "" || prior != s.owner {
			duplicated[s.text] = true
		}
	}
	for i, s := range shown {
		if len(s.container) < 2 || !duplicated[s.text] {
			continue
		}
		shown[i].text = s.container[1:].Qualify(s.text)
		out[s.out].Subject = shown[i].text
	}
}

// effectQuantity sums child quantities for the folded record.
func effectQuantity(records []record.EffectRecord) int64 {
	var total int64
	for _, r := range records {
		total += r.Quantity
	}
	return total
}

// setSubjectColumn writes NameWidth from the widest subject the ledger shows.
func setSubjectColumn(out []EffectSection, shown []shownSubject) {
	widest := subjectColumnWidth(shown)
	for i := range out {
		out[i].NameWidth = widest
	}
}

// subjectColumnWidth returns the widest subject shown, or zero when fewer
// than two rows need alignment.
func subjectColumnWidth(shown []shownSubject) int {
	if len(shown) < 2 {
		return 0
	}
	widest := 0
	for _, s := range shown {
		widest = max(widest, Cells(s.text))
	}
	return widest
}
