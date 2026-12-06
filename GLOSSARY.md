# Critical

The vocabulary of Critical, the AD&D 2e character-sheet engine for one table. One context: the
Go domain, the API, the web and the ADRs share these words. A term gives the English name (the
one the ADRs, the code and the English UI use), the French UI word in brackets, a one-line
meaning and the ADR that holds its rules. Nothing else lives here: how terms relate, the
invariants and the flow of the mechanics are in [`docs/domain-model.md`](docs/domain-model.md),
and the rules only in the ADRs ([index](docs/adr/README.md)). A PR that adds a concept updates
both files. The spelling is British in prose, UI and new identifiers
([ADR 0036](docs/adr/0036-vocabulary.md)).

A `_Code_:` line lists the exported Go domain types that are this concept's parts (`just check-glossary`
requires every exported domain type to be a term, listed on such a line, or allowlisted with a reason in
`scripts/glossary-allowlist.txt`).

Marks: _(future)_ a concept the project will model but has not yet; _(planned)_ decided and
scheduled. A French word marked _(to confirm)_ comes from a book that is not in the rulebooks
clone.

## Language

### The character

**Character** (fr: personnage):
A player character, owned by one user. [ADR 0029](docs/adr/0029-users-login-and-access.md) step 7, [ADR 0030](docs/adr/0030-classes-and-races.md).

**Character sheet** (fr: feuille de personnage):
The record the app keeps and shows during play. [ADR 0030](docs/adr/0030-classes-and-races.md).
_Avoid_: fiche, "the sheet" for the Google import (not part of the domain).

**Character view** (fr: vue du personnage):
The read-only projection of a character the services depend on, built in one place from the stored character and its derived figures, with one way to ask for its primary or a given class entry; not the entity and not the wire. [ADR 0045](docs/adr/0045-character-view.md) (proposed).
_Code_: View

**Player** (fr: joueur):
The person at the table playing the character; also the ordinary user role (`player`).

**DM** (fr: MJ):
The Dungeon Master, whose rulings the player enters. _Avoid_: GM, MD.

**Kelsen**:
The seed character, the table's level 15 bard, loaded from `seeds/character.json`.

**Class** (fr: classe):
What a character is trained as: bard, fighter, mage, cleric, thief today. [ADR 0030](docs/adr/0030-classes-and-races.md) steps 1 and 21, [ADR 0040](docs/adr/0040-classes-are-data.md).

**Class definition** (fr: définition de classe):
A class as catalogue data (format 11): group, prime requisites, ability minimums, alignments, XP rows, hit dice, spell progression and its class features. The app reads the group, prime requisites, minimums, alignments, XP rows, spell progression and class features so far; the rest moves with its readers. [ADR 0040](docs/adr/0040-classes-are-data.md) step 1.
_Avoid_: class table (a rule table is something else).
_Code_: Class

**Class registry** (fr: registre des classes):
The validated class, group and race definitions of the catalogue, in its order; every reader asks it for a class's group, prime requisites, minimums, alignments or XP, never a Go list of classes. Built at start-up, which refuses a broken definition. [ADR 0040](docs/adr/0040-classes-are-data.md) steps 5 and 8.
_Code_: Registry

**Class group** (fr: groupe de classes):
Warrior, wizard, priest or rogue: the grouping the tables are read by; a field of the class definition. [ADR 0030](docs/adr/0030-classes-and-races.md) step 2, [ADR 0040](docs/adr/0040-classes-are-data.md) step 1.2.
_Code_: Group

**Class entry** (fr: classe du personnage):
One class of a character with its own realized level and XP, **active** (it earns XP and levels) or **frozen** (a dual-class's old class, with the level it was left at); the class features are read through it. [ADR 0040](docs/adr/0040-classes-are-data.md) step 5, [ADR 0042](docs/adr/0042-multi-class-and-dual-class.md) step 1. _Avoid_: "class" for the entry.
_Code_: Entry
_Code_: EntryState
_Code_: EntryDerived, EntryView, ClassLevel, Classes

**Primary class entry** (fr: classe principale):
The first active class entry: the class and level the single-class screens and rules read until the multi-class math lands (the first entry when none is active). One term for what the code calls `classes.Primary` and the web `primaryClass` / `primaryLevel` (`web/src/lib/classEntries.ts`); "active class" and "primary class" are the same entry, said differently. [ADR 0042](docs/adr/0042-multi-class-and-dual-class.md) step 1.
_Code_: Primary

**Multi-class** (fr: multi-classé):
Several classes from the start (two or three active class entries), each levelling on its own, the XP split evenly between them. The user also says "dual". PHB p.43, [ADR 0042](docs/adr/0042-multi-class-and-dual-class.md).
_Avoid_: dual (for this).

**Dual-class** (fr: classes successives):
Leaving one class for a new one, the old one frozen; its abilities are used without penalty again once the new class's level passes it (the **crossover**). The user also says "serial". PHB p.43, [ADR 0042](docs/adr/0042-multi-class-and-dual-class.md).
_Avoid_: serial, multi (for this).

**Crossover** (fr: dépassement):
The moment a dual-class character's new class level passes every frozen old class's level; from then on the old class's abilities work again without warning, and its THAC0 and saves count. PHB p.43, [ADR 0042](docs/adr/0042-multi-class-and-dual-class.md) step 13.

**Dormant** (fr: en sommeil):
A dual-class's frozen class entry before the crossover: its features, spells and equipment may still be used, each use warned `dual_class_old_ability` (the XP cost is the DM's); its THAC0 and saves do not count and the new class's levels gain no hit points. [ADR 0042](docs/adr/0042-multi-class-and-dual-class.md) steps 11 and 13.
_Code_: OldClasses

**Class feature** (fr: aptitude de classe):
One ability a class grants from a level, as data: a feature kind with its parameters (turning, backstab, a skill set). [ADR 0040](docs/adr/0040-classes-are-data.md) step 3. _Avoid_: power (that is a psionic word), flag.
_Code_: Feature

**Class save bonus** (fr: bonus de classe aux jets de protection):
A bonus a class's `save_bonus` feature adds to a save whose request carries its effect tag (the psionicist's +2 against mind-affecting magic), a named modifier on the roll beside the Wisdom adjustment. [ADR 0043](docs/adr/0043-psionics.md) step 3.
_Code_: SaveBonus, ClassSaveBonus, ClassBonus

**Class limits** (fr: limites de classe):
What a class may wear and wield: the body armour columns, whether it uses a shield, the weapons it may wield (by type or catalogue code) or only blunt ones. Breaking them is a warning, never a refusal; they also give the weapon types a proficiency may be picked in. [ADR 0033](docs/adr/0033-equipment.md) step 20, [ADR 0037](docs/adr/0037-proficiencies.md) step 7, [ADR 0040](docs/adr/0040-classes-are-data.md) step 1.6.
_Code_: WeaponRef

**Feature grant** (fr: aptitude acquise):
A feature kind a character has through one of its class entries, read at that entry's level (a frozen entry's at the level it was left at); two entries granting the same kind each keep their own. [ADR 0042](docs/adr/0042-multi-class-and-dual-class.md) step 12.
_Code_: Grant, FeatureGrant

**Feature kind** (fr: type d'aptitude):
The mechanic a class feature drives, one of a closed list the code implements once (`turn_undead`, `rogue_skills`, `spellbook`…); the code switches on it, never on a class id. [ADR 0040](docs/adr/0040-classes-are-data.md) step 3.

**Kit** (fr: kit) _(future)_:
An optional specialisation of a class from the supplements; none is modelled.

**Prime requisite** (fr: caractéristique principale):
The ability a class is built on; 16 or more in every one gives the 10% XP bonus. [ADR 0040](docs/adr/0040-classes-are-data.md) step 6.

**Race** (fr: race):
One of the six PHB races, catalogue data like a class. [ADR 0030](docs/adr/0030-classes-and-races.md) step 21, [ADR 0040](docs/adr/0040-classes-are-data.md) step 2.

**Racial ability requirements** (fr: conditions raciales de caractéristiques):
A race's lowest and highest score in each ability (PHB Table 7). A race with them is restricted: it has its rows in every per-race table (level limits, thief skill adjustments); the human has none and no limit. [ADR 0040](docs/adr/0040-classes-are-data.md) step 8.
_Code_: AbilityRange

**Race trait** (fr: trait racial):
What a race brings; a computed one is typed, a trait kind with parameters (`con_save_bonus`, `no_exceptional_strength`), the others are text. [ADR 0040](docs/adr/0040-classes-are-data.md) step 4.
_Code_: Trait

**Ability score** (fr: caractéristique):
One of the six scores; the **score in effect** has the app's effects applied.
[ADR 0004](docs/adr/0004-buffs.md) steps 7 to 10, [ADR 0028](docs/adr/0028-ability-checks.md) step 2.
_Code_: Ability, Abilities, AbilityMinimum, Strength, BaseStrength

**Exceptional Strength** (fr: force exceptionnelle):
The percentile (18/01 to 18/00) a character of a class with the `exceptional_strength` feature rolls at Strength 18, unless its race has `no_exceptional_strength`. The server's derived data says when the creation form offers it. [ADR 0030](docs/adr/0030-classes-and-races.md) steps 9 and 10, [ADR 0040](docs/adr/0040-classes-are-data.md) step 3. _Avoid_: 18/xx as a name (it is the notation).
_Code_: StrScore

**Realized level** (fr: niveau acquis) and **Target level** (fr: niveau donné par l'XP):
The level taken, and the one the XP total gives; "level" alone is the realized one; the gap is the
**pending level-ups**. [ADR 0030](docs/adr/0030-classes-and-races.md) steps 3 and 7.

**Level-up** (fr: passage de niveau):
Taking one pending level. A **pending level** carries what the roll needs (the hit die, the fixed gain, the class entry it is taken in); a **taken level** is one the level-up roll reached; the **level grants** are the weapon and non-weapon slots and the skill points a level gives beyond hit points, or what is left to spend. [ADR 0030](docs/adr/0030-classes-and-races.md) step 7, [ADR 0037](docs/adr/0037-proficiencies.md) step 15.
_Code_: PendingLevel, TakenLevel, LevelGrants

**XP** and the **XP ledger** (fr: XP, registre):
Experience points, and the entries that add to the starting XP (an **award** is one entry’s amount, base plus bonus; a class entry taken later ignores the awards up to its cut-off). The **bonus classes** are the active classes with the prime requisites the +10% bonus reads, served so the web words the rule. [ADR 0015](docs/adr/0015-experience.md), [ADR 0042](docs/adr/0042-multi-class-and-dual-class.md) step 6.
_Code_: XPLedger, LevelXP, Award, BonusClass

**XP table** (fr: table d'expérience):
PHB Table 25: the XP that reaches each level of a class; a **level cell** is one row, placed against the sheet's level as past, current or future. [ADR 0015](docs/adr/0015-experience.md).
_Code_: LevelCell, CellStatus

**Hit points** (fr: points de vie):
**Max HP**, **current HP**, the **condition** (ok, badly wounded, unconscious, dead) and the HP
**floor**. [ADR 0007](docs/adr/0007-hp-ledger.md), [ADR 0011](docs/adr/0011-hp-below-zero.md).
_Code_: HPBreakdown, HPEvent, HPInput, HPLevel, HPResult, HPState

**HP ledger**:
Current HP derived from the action log, not stored. [ADR 0007](docs/adr/0007-hp-ledger.md) step 2.
_Avoid_: hp_events (a legacy table, dropped).

**Opening balance** (fr: solde d'ouverture):
The total a character's HP or PSP ledger held before its action log began: 0 for a character made in the app, the source's current deficit for a **copy**. Not an entry; nothing pops it. [ADR 0029](docs/adr/0029-users-login-and-access.md) step 12.4.
_Code_: Openings

**THAC0** (fr: TAC0), **AC** (fr: CA):
To Hit Armour Class 0; the armour class, descending. [ADR 0002](docs/adr/0002-attack-resolution.md), [ADR 0033](docs/adr/0033-equipment.md) step 10.
_Code_: AC

**AC override** (fr: CA imposée):
An AC the player sets for what the model cannot hold (the Shield spell): a number from -10 to 10 and an optional label he typed. [ADR 0033](docs/adr/0033-equipment.md) step 13.
_Code_: Override

**Saving throw** (fr: jet de sauvegarde), or **save**:
A d20 at or above the target of one of the five categories. [ADR 0006](docs/adr/0006-saving-throws.md).
_Avoid_: jet de protection.
_Code_: Save, SaveAdjustment, SaveBreakdown, SaveCategory, SaveEffect, SaveOptions, Saves, SaveType

**Mind-affecting** (fr: contre l'esprit):
A flag on a saving-throw request: the save is against mind-affecting magic, so Wisdom's magical
defence adjustment applies. [ADR 0006](docs/adr/0006-saving-throws.md) step 9.

**Magical defence adjustment** (fr: ajustement défensif contre la magie):
PHB Table 5's signed bonus by Wisdom (-6 to +4) on a mind-affecting save, one `wisdom` modifier on
the roll. [ADR 0006](docs/adr/0006-saving-throws.md) step 9.

**Spell immunity** (fr: immunité contre les sorts):
PHB Table 5's spells a character with Wisdom 19 or more is immune to, cumulative by score, as
catalogue spell ids. A save named against one of them rolls nothing and passes; a spell received
that is one of them applies nothing. [ADR 0006](docs/adr/0006-saving-throws.md) step 10.
_Code_: Immunity, SpellImmunities

### Rules and the table

**Ruleset** (fr: ensemble de règles):
The set of rules a game plays by: the book rules plus its house rules. [ADR 0041](docs/adr/0041-ruleset.md).

**House rule** (fr: règle maison):
A rule the table decided that differs from the books (the crit table, multi-class for every race).
_Avoid_: homebrew.

**House rule setting** (fr: réglage de règle maison):
One typed field of a ruleset's house rules (crit table, racial lift, weapon lift, level limits, success effects).
[ADR 0041](docs/adr/0041-ruleset.md) step 2.

**Level limits** (fr: limites de niveau):
The highest level a race may reach in a class (DMG Table 7), one row per race and class; the ruleset's level limits mode decides how they apply. [ADR 0040](docs/adr/0040-classes-are-data.md) step 8, [ADR 0041](docs/adr/0041-ruleset.md). _Avoid_: the name for a spell-preparation limit or a spellbook limit (those are the **spell slot** and **spellbook** limits).
_Code_: LevelLimits

**Racial lift** (fr: levée des restrictions raciales):
The house rule setting that waives the race's class restriction for a multi-class or dual-class
character (two switches, both on by default). [ADR 0041](docs/adr/0041-ruleset.md) step 2.2.
_Code_: RacialLift

**Weapon lift** (fr: levée de la limite d'armes):
The house rule setting that lets a multi-class character's blunt-only class entry stop restricting
every weapon to its own (one switch, off by default: the book's rule). A single-class or dual-class
character is unchanged. [ADR 0041](docs/adr/0041-ruleset.md) step 2.5.
_Code_: WeaponLift

**Level limits mode** (fr: mode des limites de niveau):
How the racial level limits apply; `warn` (a warning on the character, never a refusal or a cap)
is the only value. [ADR 0041](docs/adr/0041-ruleset.md) step 2.3.
_Code_: LevelLimitsMode

**Success effect** (fr: effet de réussite):
The house rule setting that says which buff a successful check of a proficiency puts on the
character (Tumbling: AC -4 for the round). [ADR 0041](docs/adr/0041-ruleset.md) step 2.4.
_Code_: SuccessEffect

**Game** / **Campaign** (fr: partie / campagne) _(future)_:
One running game of the table, with a ruleset, a party and sessions. The two words are not
settled apart.

**Game session** (fr: séance de jeu) _(future)_:
One evening of play inside a game. _Avoid_: session alone (that is a login, below).

**Party** (fr: groupe d'aventuriers) _(future)_:
The characters adventuring together in a game.

### Psionics

**Psionicist** (fr: psioniste) _(planned)_:
The psionic class of the Complete Psionics Handbook, whose powers cost PSP. [ADR 0043](docs/adr/0043-psionics.md) step 1. _Avoid_: psioniciste (not the book's word).

**PSP** (fr: PFP, points de force psionique):
Psionic strength points, the pool a psionicist spends on powers: a maximum, and a ledger of deltas on the action log; recovered over hours of an activity at Table 6's hourly rates. [ADR 0043](docs/adr/0043-psionics.md) steps 4 to 7.
_Code_: Psionics, PSPRule, PSPPerLevel, PSPMax, PSPBreakdown, PSPState, InherentPotentialRow, PSPPool, RecoveryRates, PSPGain

**Discipline** (fr: discipline):
One of the six fields a psionic power belongs to (telepathy, say); catalogue data. [ADR 0043](docs/adr/0043-psionics.md) steps 8 and 9. _Avoid_: for the magic school (that is a **school**).
_Code_: Discipline

**Power** (fr: pouvoir):
A psionic power of the catalogue (format 13, 152 of them, en and fr): a name, a discipline, a kind (science, devotion, defence mode or attack mode), a power score, costs, prerequisites and texts; searched in the lookup beside the spells. Only a psionic word: a class's ability is a **class feature**. [ADR 0043](docs/adr/0043-psionics.md) step 8, [ADR 0021](docs/adr/0021-spell-catalogue.md) step 20.3.
_Code_: Power

**Known powers** (fr: pouvoirs connus):
The list of picks a psionicist holds, in his order: a discipline, a power, or a relearn of a science or devotion (kept as a rule term, shown as "Relearn: +1 score" / "Réapprendre : +1 au score": +1 to its score, one more slot); the **allowance** is Table 4's cumulative count of each kind at his psionics level, and what the list takes is **used**. Stored per character, served in the derived data and saved whole over `PUT /api/psionics/picks` as one undoable `psionic_pick` entry; a list over the rules is refused with the rule's code. [ADR 0043](docs/adr/0043-psionics.md) step 9.
_Code_: PowerKnowledge, Allowance, Used

**Primary discipline** (fr: discipline primaire) _(planned)_:
The first discipline a psionicist picks; no other discipline may hold as many of his sciences or devotions. [ADR 0043](docs/adr/0043-psionics.md) step 9.

**Science** (fr: science) _(planned)_:
A major psionic power, learned within a discipline. [ADR 0043](docs/adr/0043-psionics.md) step 9.

**Devotion** (fr: dévotion) _(planned)_:
A minor psionic power, learned within a discipline; at least twice as many as the sciences in it. [ADR 0043](docs/adr/0043-psionics.md) step 9.

**Power score** (fr: score de pouvoir):
A power's target: an ability score plus or minus the power's number; the catalogue holds the pair, the roll against it is planned. [ADR 0043](docs/adr/0043-psionics.md) step 10.
_Code_: PowerScore

**Power effect** (fr: effet de pouvoir):
What a power does to the psionicist who uses it, in the buff effect keys (AC, to-hit, damage, save bonus, Strength, initiative, weapon kind), applied while the power is maintained; optional catalogue data (format 21), read at start and checked against the power's maintenance and kind. A power's other results stay text. [ADR 0043](docs/adr/0043-psionics.md) step 17, [ADR 0021](docs/adr/0021-spell-catalogue.md) step 29.
_Code_: PowerEffect

**Power check** (fr: jet de pouvoir):
The d20 roll at or under the power score that decides whether a psionic power works; logged as a `power_check` entry with its breakdown and the PSPs spent. [ADR 0043](docs/adr/0043-psionics.md) steps 10 and 11. _Avoid_: check (alone).
_Code_: CheckRecord

**Psychic contest** (fr: lutte psychique):
An attack mode's power check against a defence mode's: the higher successful roll wins, the defender takes ties and double failures; a power kept from an earlier round checks at +1 and its failure counts as a success of 1. [ADR 0044](docs/adr/0044-psionic-combat.md) step 6.
_Code_: ContestSide, ContestCheck, ContestRecord, DefenceRecord

**Raised defence** (fr: défense levée):
A defence mode raised for the round, paid at the raise with no roll; a buff row that ends at the next move of the round counter. **Standing defence** (fr: défense permanente): a defence mode kept at no cost (mind blank), an untimed row. The **current defence** is the raised one, else the standing one. [ADR 0044](docs/adr/0044-psionic-combat.md) steps 4 and 5.
_Code_: DefenceKind, RaiseRecord

**Opponent** (fr: adversaire):
The mind an attack or a contact names: a label the player gives (the **target**), open or closed as the DM tells, its level, the defence it raised and the DM's rolls for it. Not stored: the app keeps no opponent record. [ADR 0044](docs/adr/0044-psionic-combat.md) step 2.
_Code_: Opponent

**Tangent** (fr: tangente):
A step into a closed mind, made by an attack that wins its contest; a buff row holds one or two on one mind at a time, at 1 PSP a round. The third is **contact** (fr: contact): full contact with that mind, a row per target at 1 PSP a round. An attack on another mind breaks the tangents; an unpaid charge or letting go ends either row. [ADR 0044](docs/adr/0044-psionic-combat.md) step 3.
_Code_: TangentsChange

**Psionic attack** (fr: attaque psionique):
An attack mode's use on an opponent: one cost for two power checks, each a psychic contest against the opponent's defence (Table 14's cell on the score), half the cost when both fail; won contests are tangents on a closed mind, the mode's effect on an open or contacted one. Logged as a `psionic_attack` entry. Its **score to beat** (the score plus Table 14's cell for a defence) is served for each known attack mode before the roll, from the attack's own computation. [ADR 0044](docs/adr/0044-psionic-combat.md) step 7.
_Code_: AttackRecord, AttackCheck, AttackScore, AttackScores

**Contact power** (fr: pouvoir de contact):
The power that makes contact with an open mind (never a closed one): its cost is Table 29's row for the target's level, its score takes the distance, life-order and resisting lines (`contact_modifiers`), and a success puts the target's contact row. A power whose cost is `contact` then needs that row from an earlier round, costs only its plus amount, and keeps the contact free while it is kept up; ending the contact ends it. Logged as a `power_check` entry. [ADR 0044](docs/adr/0044-psionic-combat.md) steps 9 and 10.
_Code_: ContactRequest, ContactLine

**Initial cost** (fr: coût initial):
The PSPs a power costs when it is used; half on a failed check, rounded up. The catalogue holds a number, or the word `variable` (the player enters it) or `contact` (paid by a contact, ADR 0044 step 10) where the book prints none. [ADR 0043](docs/adr/0043-psionics.md) step 11.
_Code_: Cost

**Maintenance cost** (fr: coût de maintien):
The PSPs a maintained power costs each round (or its period) to keep it working. A successful check puts the power on the buff list as an untimed row with its cost and period; Next Round charges it (never in the round it started), and the row ends when the PSPs left cannot pay; stopping it is dismissing the row. The catalogue holds the cost (or `variable`, entered with the use) and the period. [ADR 0043](docs/adr/0043-psionics.md) steps 13 to 16.
The next Next Round's charge is previewed by the server, per maintained row and in total with the PSPs before and after (`GET /api/round/advance/preview`), so the "Maintained" card of Act > Powers shows what pressing Next Round will spend. [ADR 0047](docs/adr/0047-psionicist-screens.md) item 10.
_Code_: Maintenance, BuffEffect.MaintenanceCost, NextRoundPreview, RowCharge

**Defence mode** (fr: mode de défense) _(future)_:
A telepathic power that defends against an attack mode in psionic combat. [ADR 0043](docs/adr/0043-psionics.md) step 20.

**Attack mode** (fr: mode d'attaque) _(future)_:
A telepathic power that attacks a mind in psionic combat. [ADR 0043](docs/adr/0043-psionics.md) step 21.

### Rounds and time

**Round** (fr: tour):
The combat clock's unit: **Next round** (fr: Tour suivant), **End combat** (fr: Fin du combat),
**Set round**. [ADR 0005](docs/adr/0005-rounds-and-time.md).
_Avoid_: turn (in English a turn is ten rounds, and "turn" means turning undead here).

**Initiative** (fr: initiative):
The round's d10, lowest first; display only. [ADR 0013](docs/adr/0013-initiative.md), [ADR 0035](docs/adr/0035-equipment-screens.md) item 6.
_Code_: InitiativeItems, InitiativeModifier, InitiativeSource

**Pass time** (fr: heures écoulées):
Jumping ahead by hours outside combat. [ADR 0005](docs/adr/0005-rounds-and-time.md) steps 5 to 8.

**Long rest** (fr: repos long):
The night's rest: slots unused again, daily items refilled. [ADR 0008](docs/adr/0008-spell-slots-and-long-rest.md) steps 11 and 12.

### Rolls

**Breakdown**:
The complete explanation a roll answers with: dice, every named **modifier**, target, verdict.
_Code_: BreakdownAmmo, BreakdownDie, BreakdownModifier, BreakdownRolled, BreakdownTerm

**Modifier** (fr: modificateur):
A labelled bonus or penalty on a roll, with its **kind** (where it comes from: an ability, a buff, an item power, a weapon, a situation); the UI names it from the kind and the detail. A **contribution** is one buff's or item power's share of an additive effect, a **factor** its share of a multiplicative one, and a **situational** modifier a to-hit modifier the player enters at the table (cover, higher ground). [ADR 0004](docs/adr/0004-buffs.md) step 11, [ADR 0016](docs/adr/0016-inventory.md) step 14.
_Code_: ModifierKind, Contribution, Factor, Situational

**Dice roll** (fr: lancer de dés):
Dice thrown and what came up: the groups (count, sides, sign, subtotal) with every die in order, and the total. A **to-hit roll** is the d20 of a spell attack. [ADR 0003](docs/adr/0003-damage.md).
_Code_: Roll, Dice, DieRoll, RolledGroup, FormulaRoll, ToHitRoll

**Damage** (fr: dégâts):
The hit points a hit or a spell takes off. An attack's is the weapon dice plus named **damage terms** (strength, buffs, backstab, the crit); a spell's is read from the spell effect data as dice, a table by caster level, **parts** rolled separately each with its own save effect, or **steps** (one dice step per round or per instance); a cast rolls it at the caster level. [ADR 0003](docs/adr/0003-damage.md), [ADR 0008](docs/adr/0008-spell-slots-and-long-rest.md) steps 13 and 15.
_Code_: DamageAt, DamagePart, DamagePartAt, DamageStepAt, DamageSteps, DamageTerm, DamageTermKind, DamageResult, RolledDamage

**Attack** (fr: attaque):
The weapon attack: to-hit, **critical hit**, damage. [ADR 0002](docs/adr/0002-attack-resolution.md), [ADR 0012](docs/adr/0012-attack-against-unknown-ac.md),
[ADR 0001](docs/adr/0001-critical-hits.md), [ADR 0003](docs/adr/0003-damage.md).
_Code_: TargetSize, AttackBreakdown, AttackForm, AttackFormPatch, AttackFormView, AttackPreview, AttackRate, AttackRateView, AttackRequest, Attacks

**Target AC**, **Unknown AC** (UI: "AC unknown" / "CA inconnue", a button that forgets the target AC):
The AC the DM gives for the target, or none yet, settled by the **DM's verdict**.
[ADR 0012](docs/adr/0012-attack-against-unknown-ac.md).

**Crit table**:
The house table a critical hit is read on. [ADR 0001](docs/adr/0001-critical-hits.md).

**Weapon in hand** (fr: arme en main):
The weapon the attack form attacks with. [ADR 0033](docs/adr/0033-equipment.md) step 8.
_Code_: HeldWeapon

**Verdict** (fr: verdict):
Hit or miss.

**Check** (fr: jet):
A roll judged at or under a target: **proficiency check**, **bard skill**, **thief skill**,
**ability check**. [ADR 0014](docs/adr/0014-skill-checks.md), [ADR 0028](docs/adr/0028-ability-checks.md). _Avoid_: test (fr).
_Code_: AbilityCheckResult, CheckResult

**Check kind** (fr: nature du jet):
What a check is judged as: `proficiency`, `bardSkill` or `thiefSkill` (`skillsvc.Kind`). It names the family of the roll, not a **skill set**: the set is the class feature's list and the character's own points. [ADR 0014](docs/adr/0014-skill-checks.md) step 3.

**Skills** (fr: compétences):
Umbrella for what a character knows how to do, owned by one module. [ADR 0037](docs/adr/0037-proficiencies.md) amendment of 2026-10-20.
_Avoid_: spends.

**Proficiency** (fr: compétence diverse):
A non-weapon proficiency with its ability and modifier. [ADR 0014](docs/adr/0014-skill-checks.md). _Avoid_: RogueSkill.
_Code_: Proficiencies, ProficiencyDescription

**Bard skills**, **Thief skills** (fr: talents de barde, talents de voleur), **Skill points**:
The rogue percentages and the points entered for them, read through the class's `rogue_skills` feature: its skill set, budget and armour entries. [ADR 0030](docs/adr/0030-classes-and-races.md) steps 17 and 18, [ADR 0040](docs/adr/0040-classes-are-data.md) step 3.
_Code_: RogueSkills, SkillBudget, SkillPointsBudget, BudgetWarning, SkillPercent, PointsSheet

**Skill set** (fr: jeu de talents):
One `rogue_skills` feature a class grants and what comes of it on a character: its skill list, its own budget, skill armour and stored points, apart from any other set the character has (a thief/bard has two, and both list pick pockets). The client renders the list of sets, never a class; a creation enters points and reads a budget per set. [ADR 0040](docs/adr/0040-classes-are-data.md) step 3.5.
_Code_: SkillSet, SetPoints, SetSkill, SkillSetSkill, DraftSkillSet
A skill of a set has its own description (the set's text, in English and French, shown in the same pop-up as a proficiency's): the bard's Pick Pockets is not the thief's. [ADR 0037](docs/adr/0037-proficiencies.md) step 19.6.
_Code_: SkillDescription, SkillPair
_Avoid_: "kind of thief / bard skill" for a set (that is the **check kind**).

**Proficiency slot** (fr: emplacement de compétence):
One unit of the proficiency budget, **weapon** or **non-weapon**; **over budget** or **to spend** (UI: the red pill on the rail's Skills entry, with a text alternative "Something is left to spend in Skills" / "Il reste à dépenser dans Compétences", shown only while a slot or skill point is unspent or a pool is over budget; it replaced the "Slots to spend" / "Assigner" chip of the character card).
[ADR 0037](docs/adr/0037-proficiencies.md) steps 3, 10 and 11.
_Code_: ProficiencySlots, NonweaponPool, Spending

**Pick** (fr: choix):
One proficiency the character has, with the slots spent on it. [ADR 0037](docs/adr/0037-proficiencies.md) steps 2, 6, 7 and 12.
_Code_: Picks, PickFigures, WeaponPick, WeaponPickFigures, WeaponFigure

**Free proficiency** (fr: compétence offerte):
A non-weapon proficiency a class grants at no slot cost (the `free_proficiencies` feature kind: the bard's reading and writing, local history, singing and musical instrument). Held, it is a pick of cost 0 whose slots are all extra slots; not held, it is **offered** (a reminder, never a pick written for the player). [ADR 0037](docs/adr/0037-proficiencies.md) step 22.

**Language** (fr: langue):
A language a character speaks: its race's native one, then picked ones, each past the race's list costing a non-weapon slot; the catalogue (format 8) lists them. [ADR 0032](docs/adr/0032-character-identity-and-creation-rolls.md) step 4, [ADR 0037](docs/adr/0037-proficiencies.md) step 6. Not the invite's mail language (`authsvc.Language`: `en` or `fr`, [ADR 0029](docs/adr/0029-users-login-and-access.md) step 2.5).
_Code_: Languages

**Proficiency crossover** (fr: groupes accessibles):
One row of PHB Table 38: the proficiency groups a class learns at the table's cost (the others cost one more). Not the dual-class **crossover**. [ADR 0037](docs/adr/0037-proficiencies.md) steps 1 and 2.
_Code_: Crossover

**Weapon proficiency** (fr: compétence martiale):
A pick of a weapon: one catalogue weapon by its code (a quarterstaff and a heavy horse lance are two
picks), with the **non-proficiency penalty** (fr: malus de non-maîtrise) otherwise, a weapon with no
catalogue code included; **specialization** (fr: spécialisation) is more slots on one weapon, at its
weapon type's cost. A **type pick to redo** (fr: maîtrise à refaire) is a weapon-type pick of before
that owned no weapon of the type: listed for the player, its slots back to spend.
[ADR 0037](docs/adr/0037-proficiencies.md) steps 7 to 9 and 21.
_Code_: WeaponRedo

**Adjustment** (fr: ajustement):
The DM's correction of a save or check after the roll. [ADR 0006](docs/adr/0006-saving-throws.md) steps 5 to 8, [ADR 0014](docs/adr/0014-skill-checks.md) steps 5 to 8.

**Dice composer** (fr: dés), **Formula**, **Favourite**:
The free roll of the dice footer, its `NdM±K` formula and the saved formulas.
_Code_: Formula, Favourite

### Effects

**Buff** (UI: Effect, fr: effet):
An active effect on the character, **timed**, **charged**, both, or **until dismissed**. [ADR 0004](docs/adr/0004-buffs.md).
_Avoid_: bonus, buff (in the UI); effect (in prose, for a buff).
_Code_: AppliedBuff, BuffEdit, BuffEffect, BuffEffects, BuffModifiers, Buffs, BuffStatus, CastBuff, SuccessBuff

**Duration** (fr: durée):
How long a buff or a spell's effect lasts: rounds, instant, until dismissed and the like (the duration kind), in rounds on the round counter, a charged one by its **charges**. [ADR 0004](docs/adr/0004-buffs.md), [ADR 0005](docs/adr/0005-rounds-and-time.md).
_Code_: DurationKind

**End effect** (fr: effet de fin):
An effect a spell applies when its row ends, by one of its **end causes** (expired, dismissed, removed…): a heal or a damage rolled once, with the result as an **end result** beside the HP before and after. [ADR 0004](docs/adr/0004-buffs.md) step 21.
_Code_: EndEffect, EndEffectRoll, EndKind, EndCause, EndResult

**Saved buff** (UI: Saved effect, fr: effet enregistré):
A buff kept as a template.

**Item power** (fr: pouvoir d'objet):
An effect an item carries while its trigger is met. [ADR 0016](docs/adr/0016-inventory.md) steps 9 to 16.

**Aggregate**:
The one combination of buffs and item powers that feeds every roll. [ADR 0004](docs/adr/0004-buffs.md) step 11.

**Received spell** (fr: sort reçu):
A spell someone else cast on the character. [ADR 0004](docs/adr/0004-buffs.md) step 19. _Avoid_: sort lancé sur moi.
The recipient can enter the caster's roll totals. A **roll prompt** names the effect and formula
whose total the spell needs. [ADR 0008](docs/adr/0008-spell-slots-and-long-rest.md) step 18.
_Code_: RollPrompt

**Spell effect data**:
What a spell does mechanically, read from `seeds/spell_effects.json`. [ADR 0008](docs/adr/0008-spell-slots-and-long-rest.md) step 8.
_Avoid_: "effect" alone.
_Code_: AbilityGain, Charges, LevelDice, StepPer, Target, TargetChoice

### Spells

**Spell** (fr: sort):
A catalogue spell. [ADR 0021](docs/adr/0021-spell-catalogue.md).
_Code_: Spells, SpellCatalogue, SpellFailure, SpellLevelCount, SpellName, SpellOption, Tier

**Area of effect** (fr: zone d'effet):
Where a spell reaches, as the catalogue words it ("20-ft. radius", "1 creature/level"): its kind (area, targets, self, touch), shape and extents; an **area value** is the same computed for a caster level. [ADR 0021](docs/adr/0021-spell-catalogue.md).
_Code_: AreaValue

**Spell components** (fr: composantes):
A spell's verbal, somatic and material components (V, S, M), kept as the book words them. [ADR 0021](docs/adr/0021-spell-catalogue.md).
_Code_: Components

**Spellbook** (fr: grimoire):
The spells a character knows. [ADR 0008](docs/adr/0008-spell-slots-and-long-rest.md) step 3, [ADR 0030](docs/adr/0030-classes-and-races.md) step 20.
_Avoid_: livre de sorts.
_Code_: SpellbookEntry, SpellbookOption, SpellbookRules, StartingBook, StartingSpellbook, Limits

**Free spell** (fr: sort gratuit):
A spell a level grants without a roll (the mage's): the realized level that grants it and the spell level it must be of. [ADR 0030](docs/adr/0030-classes-and-races.md) step 20.8.
_Code_: FreeSpell, FreeSpells

**Learn** (fr: apprendre) / **Add** (fr: ajouter; UI: "Add to spellbook" / "Ajouter au grimoire", so it is not read as the spell page's "Track as effect" / "Suivre comme effet"):
Write a spell into the spellbook with the Intelligence roll, or with none; each entry keeps its
**origin**. [ADR 0030](docs/adr/0030-classes-and-races.md) step 20.

**Spell slot** (fr: emplacement de sort):
One prepared spell, cast once until the next long rest; the **preparation** (fr: préparation) is
the slot list, the **slot allotment** the class's number per level, an **extra slot** a granted one; the **level limit** (`prepsvc.LevelLimit`, not the race's **level limits**) is how many spells of one level may be prepared.
[ADR 0008](docs/adr/0008-spell-slots-and-long-rest.md) steps 1, 2 and 9.
_Code_: Slots, GrantSlots, LevelLimit

**Cast** (fr: lancer):
Spending a slot; **spell failure** is the low-Wisdom d100. [ADR 0008](docs/adr/0008-spell-slots-and-long-rest.md) steps 6 to 16,
[ADR 0030](docs/adr/0030-classes-and-races.md) step 14.
_Code_: CastAttack, CastBreakdown, CastDamage, CastDamagePart, CastFailure, CastInputs, CastItem, CastOn, CastRequest, CastResult, CastSave, CastTiming, CastUntracked, CastingTime

**Exposure** (fr: exposition):
One round of damage to whoever stands in a spell's area. [ADR 0008](docs/adr/0008-spell-slots-and-long-rest.md) step 16.
_Code_: ExposureAt, ExposureAtWire, ExposureBreakdown, ExposureRequest, ExposureResult

**Cast-time heal** (fr: soin à l'incantation):
Hit points a heal spell gives back at once when it is cast or received, through the HP ledger on its bearer. [ADR 0008](docs/adr/0008-spell-slots-and-long-rest.md) step 17. _Avoid_: end effect (a heal when a row ends).
_Code_: Heal, HealResult, CastHeal

**Turn undead** (fr: renvoi des morts-vivants):
A cleric's turning roll against an undead type. [ADR 0030](docs/adr/0030-classes-and-races.md) step 16. _Avoid_: turn (alone).
_Code_: TurningTarget, TurningCell

**Sphere** (fr: sphère):
A priest spell's sphere of access. [ADR 0030](docs/adr/0030-classes-and-races.md) step 15.
_Code_: SphereAccess, Spheres

**School** (fr: école):
A wizard spell's school of magic: the book's raw text, shown as written, and zero or more of nine catalogue codes (the PHB's eight greater schools and lesser divination) that a specialist's rules read. A wizard spell's **standing** for a specialist is opposed, of his school or other. [ADR 0050](docs/adr/0050-specialist-wizards.md) steps 1 and 5. _Avoid_: discipline (psionic), sphere (priest).
_Code_: Schools, Standing

**Specialist wizard** (fr: spécialiste):
A wizard-group class that specializes in a school through the `school_specialization` feature (abjurer, conjurer, diviner, enchanter, illusionist, invoker, necromancer, transmuter): a school slot per spell level, ±15% to learn, a free spell of his school, and _(planned)_ ±1 on saves. Created like a mage; a race outside PHB Table 22's warns, and only a gnome illusionist may be multi-class. [ADR 0050](docs/adr/0050-specialist-wizards.md). _Avoid_: specialization (that is the fighter's **weapon specialization**), mage (the wizard who does not specialize).
_Code_: SchoolSpecialization, Specialization

**Opposition school** (fr: école d'opposition):
A school a specialist may never learn or prepare a spell of (PHB Table 22); a spell of two schools is opposed when either is. [ADR 0050](docs/adr/0050-specialist-wizards.md) step 5.

**School slot** (fr: emplacement d'école _(to confirm)_):
A specialist's one extra spell of a spell level he has slots in, which only a spell of his school may fill; a preparation rule, not a marked slot. [ADR 0050](docs/adr/0050-specialist-wizards.md) step 10. _Avoid_: extra slot (that is one a spell grants).

**School switch** (fr: changer d'école):
Changing a class entry from the mage to a specialist, back, or to another specialist, XP and level kept. The **switch targets** of an entry are the classes it could become (same group, a spellbook, a specialist on one side, not held by another entry), each with its schools, opposition schools, **minimums** against the sheet's scores, the race warning and the refusal the switch would give; the picker shows them and the server alone judges them. [ADR 0050](docs/adr/0050-specialist-wizards.md) steps 15.6 to 15.8.
_Code_: TargetList, Minimum

### Possessions

**Item** (fr: objet):
One possession of any kind. [ADR 0016](docs/adr/0016-inventory.md), [ADR 0033](docs/adr/0033-equipment.md).
_Avoid_: piece, possession, equipment (for one item), combat item.
_Code_: Items, ItemInput, ItemPatch, ConsumedItem, ConsumeItem, Category

**Inventory** (fr: inventaire):
The character's list of items, and its screen. [ADR 0016](docs/adr/0016-inventory.md), [ADR 0035](docs/adr/0035-equipment-screens.md) items 2 and 7.

**Item ability** (fr: capacité):
A trait of any item that is used, with a usage limit and effects. An item holds a list of them (the `abilities` column: NULL is an item not yet converted from its behaviour, an empty list one converted with none); the list is stored, served and edited with the item and carried by `item_edit` entries and snapshots. The conversion of an item's old behaviour and count into abilities runs at every start for the rows still NULL, and when an old snapshot is popped ([ADR 0049](docs/adr/0049-item-abilities.md) steps 18 to 20); an item whose counter is an ability's (per day or charges) is one object, its `count` is 1 and the counter is the ability's `left`. Using one pays the limit, runs the effects and logs one `item_use` entry that undo takes back; the long rest refills the per-day ones; the server serves for each whether it can be used now and why not. Its Go type is `Ability` (a name the **Ability score** alias already holds). A **spell effect** casts a spell at a fixed caster level through the cast service (no slot, no failure roll, no casting-time initiative); what the spell asks of the player at the cast (the target's AC, the item to spend, the split of granted slots, the mode, the buff's target) is answered in the use's request, by the effect's index. [ADR 0049](docs/adr/0049-item-abilities.md) steps 4 to 7, 9, 10, 12 and 18. _Avoid_: power (an item power is passive), ability alone (an ability score).
_Code_: Effect, EffectKind, SpellAsks, UseAsks, SpellCast, Caster

**Usage limit** (fr: limite d'usage):
How often an item ability may be used: unlimited, N per day, N charges (each use costing some), or spent with the item. [ADR 0049](docs/adr/0049-item-abilities.md) step 5.
_Code_: Limit, LimitKind

**Behaviour** (fr: comportement; UI: the item form field "How it is used" / "Mode d'usage", its options "Quantity" / "Quantité" for `stock`, "Charges", "Daily"; the form's "Effect dice" and "Effect save" read "Dice rolled on use" / "Dés lancés à l'usage" and "Save against the effect" / "JS contre l'effet"):
How an item's count moves: `stock`, `charges`, `daily`; **use** and **restock**. [ADR 0016](docs/adr/0016-inventory.md) steps 1 to 3. _(Planned: replaced by a quantity and item abilities, [ADR 0049](docs/adr/0049-item-abilities.md).)_

**Ammunition** (fr: munition):
An item a launcher fires, by **ammo kind**. [ADR 0016](docs/adr/0016-inventory.md) step 6.
_Code_: AmmoChoice, AmmoUse

**Weapon** (fr: arme):
A possession that attacks, by **weapon kind** (melee or missile; fr: mêlée / tir) and **weapon
type**. [ADR 0030](docs/adr/0030-classes-and-races.md) step 23, [ADR 0037](docs/adr/0037-proficiencies.md) step 9.
_Code_: Weapons, WeaponKind, WeaponPool, WeaponOption

**Strength bow** (fr: arc de force), **Strength rating** (fr: force de l'arc):
A bow (long or short, composite included) built for a given Strength, its **Strength rating** (a score, 18/xx allowed); the archer adds Strength's bonus up to the rating. A bow without a rating is an ordinary bow; a Strength penalty applies to every bow, and a crossbow never takes Strength. [ADR 0002](docs/adr/0002-attack-resolution.md) step 4, [ADR 0033](docs/adr/0033-equipment.md) step 3.
_Code_: StrengthRating

**Equipment** (fr: équipement):
The topic of [ADR 0033](docs/adr/0033-equipment.md) and the catalogue's reference data for gear. Not a synonym of inventory or item.

**Equipped** (fr: équipé), **Equip** / **Unequip** (fr: équiper / retirer):
The UI's word for a worn or wielded item. [ADR 0033](docs/adr/0033-equipment.md) step 6, [ADR 0035](docs/adr/0035-equipment-screens.md) item 3.

**Shield** (fr: bouclier):
A catalogue shield with its AC against melee and against missiles; whether a class may use one is a **class limit**. [ADR 0033](docs/adr/0033-equipment.md) steps 10 and 20.

**Weapon versus armour** (fr: arme contre armure):
PHB Table 52: the adjustment by damage type (slashing, piercing, bludgeoning) of a weapon against each armour row, one row per armour. [ADR 0021](docs/adr/0021-spell-catalogue.md) step 20.
_Code_: WeaponVsArmor

**Skill armour** (fr: armure des talents):
The Table 29 column of the body armour worn. [ADR 0030](docs/adr/0030-classes-and-races.md) step 17, [ADR 0033](docs/adr/0033-equipment.md) step 14.
_Code_: SkillArmorRow, CarryOver

### The action log

**Action log** (UI: Journal, fr: journal):
The append-only log of everything that happens at the table. [ADR 0007](docs/adr/0007-hp-ledger.md), [ADR 0010](docs/adr/0010-action-stack-and-undo.md).
_Avoid_: combat log, HP log.

**Entry** (fr: entrée):
One logged action: a **kind**, a **payload**, an **HP delta**, **snapshots**; a **roll kind** shows the result card.
[ADR 0018](docs/adr/0018-transactions-and-undo.md) step 4.

**Snapshot**, **State key**, **Restorer**:
The before and after of one piece of state, its key, and what writes the before back.
[ADR 0010](docs/adr/0010-action-stack-and-undo.md) step 2.

**Transaction** (fr: action):
Everything one request logged, popped whole by one undo. [ADR 0018](docs/adr/0018-transactions-and-undo.md) step 1.

**Undo** (fr: annuler), **Redo** (fr: rétablir):
Pop the newest transaction (the **top**), or replay the newest popped one.
[ADR 0010](docs/adr/0010-action-stack-and-undo.md), [ADR 0018](docs/adr/0018-transactions-and-undo.md), [ADR 0019](docs/adr/0019-redo.md).
_Avoid_: void, pop (in the UI).

**Correction** (fr: correction):
An audited event on an entry, never an edit: **void**, **amend**, **correction step**.
[ADR 0007](docs/adr/0007-hp-ledger.md) step 7, [ADR 0010](docs/adr/0010-action-stack-and-undo.md) step 6.

### Reference data

**Catalogue** (fr: catalogue):
The one JSON artifact of reference data built from the rulebooks. [ADR 0021](docs/adr/0021-spell-catalogue.md).
_Avoid_: catalog.

**Seeds**:
The JSON files under `seeds/` that fill an empty database. [ADR 0021](docs/adr/0021-spell-catalogue.md) step 2.

**Rule table** (fr: table):
A PHB or DMG table carried by the catalogue. [ADR 0021](docs/adr/0021-spell-catalogue.md) steps 9 to 11.
_Code_: ClassTables, SkillTables, Tables

**Localized text** (fr: texte localisé):
A text in a human language, served as a language map. [ADR 0023](docs/adr/0023-localized-text.md).

### Users and access

**User** (fr: utilisateur):
A person who logs in with Google; role `player` or `admin`. [ADR 0029](docs/adr/0029-users-login-and-access.md) step 1.
_Avoid_: account (except for the cog menu's account group).

**Admin** (fr: administrateur), **Root admin** (fr: administrateur principal):
A user who manages users and invites; the one admin the app cannot disable. [ADR 0029](docs/adr/0029-users-login-and-access.md) steps 1 and 5.

**Invite** (fr: invitation):
An email an admin authorises to log in. [ADR 0029](docs/adr/0029-users-login-and-access.md) step 2.

**Session** (fr: session):
A logged-in browser, 30 days. [ADR 0029](docs/adr/0029-users-login-and-access.md) step 4. Not a **game session**.

**Current character** (fr: personnage joué):
The one a request acts on; **switch** and **retire** (fr: retirer). [ADR 0029](docs/adr/0029-users-login-and-access.md) step 7.

**Copy** (fr: copie):
A new character of the caller's made from any character they may read: everything but its history (the action log), named by the web. [ADR 0029](docs/adr/0029-users-login-and-access.md) step 12. _Avoid_: clone, duplicate.

**Roster** (fr: vos personnages):
The user's list of characters. [ADR 0034](docs/adr/0034-onboarding-screens.md) step 7.

### The screen

**Dashboard** (fr: tableau de bord):
The play screen. [ADR 0022](docs/adr/0022-activity-focus-layout.md) step 2. _Avoid_: "the sheet" for the screen.

**Header card**, **Character card** (fr: Personnage), **Rail**, **Stage**, **Dice footer**:
The regions of the dashboard. [ADR 0022](docs/adr/0022-activity-focus-layout.md) steps 2.2 to 2.6.

**Activity** (fr: activité):
What the stage shows: **Act** (fr: Agir), **Spells** (the lookup, named **Powers**, **Spells and powers** or **Reference** by what the character has: fr Sorts, Pouvoirs, Sorts et pouvoirs, Référence), **Experience**, **Inventory**.
[ADR 0022](docs/adr/0022-activity-focus-layout.md) steps 2.4 and 2.5.

**Now band** and **Result card** (fr: dernier résultat):
The Act stage's top, and the card of the latest roll; **Last result** is its header echo.
[ADR 0022](docs/adr/0022-activity-focus-layout.md) step 2.5, [ADR 0027](docs/adr/0027-space-follows-frequency-of-use.md).

**Journal** (fr: journal):
The action log on screen. [ADR 0022](docs/adr/0022-activity-focus-layout.md) step 5.

**Cog menu** (fr: réglages):
The settings popover of the dice footer. [ADR 0034](docs/adr/0034-onboarding-screens.md) step 8.

**Intro** and **Creation flow** (fr: création):
The first screen of a user without a character, and the stepped creation. [ADR 0034](docs/adr/0034-onboarding-screens.md) steps 1 to 6.
_Code_: NewCharacter

**Creation options** (fr: choix de la création):
What the server offers the creation form: the creatable classes with the races each admits and the alignments, hit die and skills they bring, each race's ability adjustments, languages and identity figures, the ranges an entered value must fall in (the ones Create checks), and the classes a set of scores leaves unmet. [ADR 0034](docs/adr/0034-onboarding-screens.md) steps 1 to 6, [ADR 0032](docs/adr/0032-character-identity-and-creation-rolls.md) steps 2 and 5.
_Code_: CreationOptions, ClassOption, ClassUnmet, RaceAdjustmentOption, RaceIdentityOption, RaceLanguageOption, FigureOption

**Race identity** (fr: apparence de la race):
A race's height, weight and age rows (PHB Tables 10 and 11), from which the creation rolls the figures of a new character. [ADR 0040](docs/adr/0040-classes-are-data.md) step 2, [ADR 0032](docs/adr/0032-character-identity-and-creation-rolls.md) step 5.
_Avoid_: for `authsvc.Identity`, a login claim from the Google ID token (that is no race identity).
_Code_: Identity

**Ability score method** (fr: méthode de tirage des caractéristiques):
One of the six ways of rolling the ability scores (DMG chapter 1): how many totals, of how many dice, and how the player assigns them. [ADR 0032](docs/adr/0032-character-identity-and-creation-rolls.md) step 6.
_Code_: ScoreMethod, ScoreRoll

**Theme** (fr: thème):
One of the four colour themes. [ADR 0026](docs/adr/0026-contrast-ladder-raised-stage-four-themes.md).

**Fil**, **Moi** (retired):
The two columns of [ADR 0009](docs/adr/0009-dashboard-layout-and-theme-system.md)'s dashboard, replaced by
[ADR 0022](docs/adr/0022-activity-focus-layout.md). _Avoid_ in anything new.
