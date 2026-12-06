# Domain model

How the terms of [`GLOSSARY.md`](../GLOSSARY.md) relate: the entities, their relations, their
invariants and which ADR computes what. The glossary names things in one line each; this file
explains how they fit. The rules and their numbers live only in the ADRs
([index](adr/README.md)); this file points to them and never restates a figure
([ADR 0036](adr/0036-vocabulary.md) step 8). A PR that adds a concept updates this file and the
glossary together.

Marks: **built** is in the code today; **planned** is decided and scheduled; **future** is
expected but not designed. Today's code is the reference for what is built; where a planned entity
replaces a built one, the section says so.

## Overview

```mermaid
erDiagram
    USER ||--o{ CHARACTER : owns
    CHARACTER ||--|{ CLASS_ENTRY : "has (one to three; one today)"
    CHARACTER }o--|| RACE : "is of"
    CHARACTER ||--|| ABILITY_SCORES : has
    CHARACTER ||--o{ LEDGER_ENTRY : "derives HP and XP from"
    CHARACTER ||--o{ BUFF : "has active"
    CHARACTER ||--o{ ITEM : carries
    CHARACTER ||--o{ SPELLBOOK_ENTRY : knows
    CHARACTER ||--o{ PICK : "has proficiencies"
    CLASS_ENTRY }o--|| CLASS : "is a"
    CLASS }o--|| CLASS_GROUP : "belongs to"
    CLASS ||--o{ CLASS_FEATURE : grants
    RACE ||--o{ RACE_TRAIT : has
    RULESET ||--o{ HOUSE_RULE : holds
    GAME }o--|| RULESET : "plays by (future)"
    GAME ||--o{ GAME_SESSION : "has (future)"
    GAME ||--|| PARTY : "has (future)"
    PARTY }o--o{ CHARACTER : "gathers (future)"
```

`RULESET`, `HOUSE_RULE`, `GAME`, `GAME_SESSION`, `PARTY`, `CLASS_FEATURE` and the plurality of
`CLASS_ENTRY` beyond one do not exist yet; the other boxes do, in some form. Each is described in its
section below.

## Character (built)

A player character, owned by one user ([ADR 0029](adr/0029-users-login-and-access.md) step 7). It
holds the inputs, and every figure is derived from them, never entered
([ADR 0030](adr/0030-classes-and-races.md)):

- **Class entries** (built, one entry per character so far): one to three, each with a class, a
  realized level, its starting XP and a state (active, or frozen with the level it was left at;
  [ADR 0042](adr/0042-multi-class-and-dual-class.md) step 1; table `character_classes`, domain
  `classes.Entry`, wire `classes[]`). Every character today has the one active entry its class,
  level and XP total gave at migration 035; the rules read the first active entry, the
  **primary class entry** (`classes.Primary`; the web's `primaryClass` and `primaryLevel`), until
  the multi-class math lands.
- **Race**, with its traits.
- **Ability scores**: six stored scores; the **score in effect** adds the app's effects
  ([ADR 0004](adr/0004-buffs.md) steps 7 to 10).
- **Ledgers**: HP ([ADR 0007](adr/0007-hp-ledger.md)) and XP ([ADR 0015](adr/0015-experience.md)).
  Current HP is a sum over the action log; the XP total is the starting XP plus its entries.
  A character may start a ledger with an **opening balance** (`hp_opening`, `psp_opening`, 0 unless it
  is a **copy**): the total the ledger held before its log began, which the sum adds
  ([ADR 0029](adr/0029-users-login-and-access.md) step 12.4). A copy has its own rows, a copy of its
  source's but the action log (the history), and an owner: the caller.
- **Possessions and knowledge**: items, the spellbook, the proficiency picks (a weapon pick names a
  catalogue weapon by code, a weapon piece is proficient when a pick names its catalogue code, and the
  type picks left to redo after migration 042 are kept with them, [ADR 0037](adr/0037-proficiencies.md)
  step 21; a non-weapon id a class entry's `free_proficiencies` feature grants costs 0, and one not held
  is offered, never written for the player, step 22), the skill points (per
  skill set: one set for each `rogue_skills` feature the classes grant, each with its own budget,
  [ADR 0040](adr/0040-classes-are-data.md) step 3.5).

Invariants:

- A level is the **realized** level; the **target** level is a function of the XP, and the gap is
  the pending level-ups ([ADR 0030](adr/0030-classes-and-races.md) steps 3 and 7). Nothing derives
  from the target level.
- Nothing a rule derives (THAC0, saves, slots, skill percentages) is stored on the character.
- Every change goes through the action log, so it can be undone ([ADR 0018](adr/0018-transactions-and-undo.md)).

### The character view (proposed)

The services do not read the stored character: they read a **character view**, a read-only
projection that `charactersvc` builds in one place after the derivation ([ADR 0045](adr/0045-character-view.md);
proposed, not built). It holds the identity, the scores, the class entries with their derived
figures and the character's derived figures; it asks "the primary entry" and "the entry of this
class" through one helper each. It is neither the entity (which also holds warnings, details and the
stored mirror) nor the wire (the DTO is the handler's own mapping, [ADR 0038](adr/0038-domain-and-wire.md)).

## Class (five classes, read from the catalogue's definitions)

A class belongs to one **class group** (warrior, wizard, priest, rogue); the THAC0, saves,
proficiency slots and by-group spell effects are read by group
([ADR 0030](adr/0030-classes-and-races.md) step 2).
[ADR 0040](adr/0040-classes-are-data.md) makes each a **class definition** in the catalogue (format 11): group, prime requisites,
ability minimums, alignments, equipment limits, XP rows, hit dice, a spell progression by
reference, and a list of **class features**. A feature is `{kind, from_level, params}`: its
**feature kind** is one of a closed list the code implements once, so a new class of known kinds
adds no code, as spell effects already work ([ADR 0008](adr/0008-spell-slots-and-long-rest.md)
step 8). A new mechanic is a new kind. A **kit** (future) would be data adding or removing
features on a class.

The **class registry** (`domain/classes`) holds the definitions, the groups and the races, checked
at start-up (ADR 0040 step 8). Every class it holds is creatable, in catalogue order. The class
list, a class's group, prime requisites (the 10% XP bonus needs 16 in every one, step 6),
ability minimums, alignments, XP rows, spell progression and class features are read from it, and
so is a group's THAC0 (Table 53). A rule asks `Class.Feature(kind, level)` (the feature at a realized
level) or, before a level is known (creation options, entry checks), whether the class lists the kind.
The spell slots come from the table the spell progression names; the derived block says which panels
apply (turning, spellbook, specialization, skills) and whether the class has **exceptional
Strength**, and the creation draft whether the form offers the 18/xx field (the class lists the kind,
the Strength entered is 18, the race rolls it). The `sphere_access` feature gives a priest's
major and minor spheres and the minor cap: spell preparation and the lookup's "Mine" filter read it.
A race's **racial ability requirements** (its ability ranges) make it **restricted**: a restricted
race has rows in every per-race table (level limits, requirements, thief skill adjustments); an
unrestricted one (the human) may have none, and is then any class with no limit. A class's
**class limits** (`Class.Equipment`: armour columns, shields, weapon types and codes, blunt only) give
the class warnings of worn and wielded pieces and, with the weapon catalogue, the catalogue weapons a
proficiency may be picked in (`Equipment.PickCodes`, derived once at import by the same rule as the
warnings: a weapon the class wields without a warning is one it may pick, ADR 0037 step 21.2). A race's **traits** (`Race.Trait(kind)`:
`con_save_bonus`, `no_exceptional_strength`, `weapon_to_hit`) and its Tables 10 and 11 **identity** rows are read from
its definition; the hit dice are still read from the rule tables (step 11.3).
A character's class is a registry id, and so is the seed's (step 9).

**Specialist wizards** ([ADR 0050](adr/0050-specialist-wizards.md); creatable, the saves and the entry switch
still planned; the entry switch is built) are eight more classes of
the wizard group: the mage's definition plus the `school_specialization` feature, whose parameters
name the class's **schools**, its **opposition schools**, Table 22's races (outside them a
`specialist_race` warning) and, for the illusionist, the races that may take it in a multi-class
character (the gnome). A wizard spell carries **school** codes; for a specialist entry it is opposed
(any of its schools in the opposition: never learned or prepared), else of his school (any of its
schools his: +15% to learn, the **school slot**, the free spell, and (planned) +1 on his saves against
it), else other (-15% to learn). An entry's class may be switched to another class of its group (mage and
specialists) by its owner, XP and level kept; opposed spells stay in the book, never prepared. The
**switch targets** (`classentrysvc.TargetList`, each `Target` with its `Minimum`s against the sheet's
scores, the race warning and the refusal the switch would give) are what the picker lists; an entry is
offered the switch when the list is not empty (step 15.8).

```mermaid
erDiagram
    CLASS_ENTRY }o--|| CLASS : "is a"
    CLASS ||--o{ CLASS_FEATURE : lists
    CLASS_FEATURE }o--|| FEATURE_KIND : "is of"
    RACE ||--o{ RACE_TRAIT : lists
    RACE_TRAIT }o--o| TRAIT_KIND : "is of (computed traits)"
```

- A character has a feature kind when one of its class entries' classes lists it at or under that
  entry's realized level; the rule reads that entry's parameters and level ([ADR 0040](adr/0040-classes-are-data.md) step 5).
- A **class save bonus** (`save_bonus`) counts where its entry's saves do (a dual-class's old class only past
  the crossover), the best one per effect tag; a save flagged with the tag carries it as a modifier (ADR 0043 step 3).
- No class, group, race or kit id appears in the code: ids live in the catalogue, seeds and tests
  ([ADR 0040](adr/0040-classes-are-data.md) step 10).

The **prime requisites** of a class are the abilities it is built on; 16 or more in every one
gives the 10% XP bonus ([ADR 0015](adr/0015-experience.md), [ADR 0040](adr/0040-classes-are-data.md) step 6). The XP
ledger lists each active class with its prime requisites (`BonusClass`) and the minimum score, so the
client words the rule for the character's own classes ([ADR 0042](adr/0042-multi-class-and-dual-class.md) step 6).

## Multi-class and dual-class (planned)

```mermaid
stateDiagram-v2
    [*] --> OneClass: creation
    [*] --> MultiClass: creation with several classes
    OneClass --> DualClass: leaves the class for a new one
    MultiClass --> MultiClass: levelled together, XP split
    DualClass --> DualClass: old class frozen, new one levelled
```

- **Multi-class**: two or three active class entries from the start, each levelling on its own;
  each XP award is split evenly among them. One figure per character (THAC0, each save) is the
  best of the entries; hit points per level are the entry's die divided by the number of classes.
- **Dual-class**: the active entry is frozen at the level it is left at and a new one begun at
  level 1; the old class's abilities are used again without penalty, and hit points gained again,
  once the new class's level passes every frozen one (the crossover). Before it the frozen entry
  is **dormant**: its features, spells and equipment are usable but each use warns
  `dual_class_old_ability`, its THAC0 and saves do not count, and the new class's levels gain no
  hit points. The computation is built (`classes.Crossed`, `classes.Dormant`), and taking a new
  class is an undoable action; creating a dual-class character is not yet. The new entry carries a
  cut-off (`ignored_awards_through`, the latest XP award at the switch): earlier awards, edited or
  removed later, never move its XP, so only awards recorded after the switch count.
- A class entry is the unit both share: a character is a list of class entries, and the two
  differ in how they are created and how their XP is spent. The rules are
  [ADR 0042](adr/0042-multi-class-and-dual-class.md) (PHB p.43 onwards).
- The table lifted the racial restriction on both (user, 2026-10-21), so the allowed
  combinations come from the ruleset, not from the race.

## Race (built)

One of the six PHB races. A race has **traits**: ability adjustments, level limits per class,
the languages, and the percentage adjustments of the thief skills
([ADR 0030](adr/0030-classes-and-races.md) steps 17, 21 and 22). Traits are data in the catalogue
([ADR 0040](adr/0040-classes-are-data.md) steps 2 and 4): the computed ones are typed (`con_save_bonus`, `no_exceptional_strength`, `weapon_to_hit`: the elf's and halfling's to-hit bonus by weapon type, and with every hurled weapon when `hurled`, a `race` modifier on the attack),
the others text; a human is a race with no traits. The level limits and the classes a race
admits are book data; how they apply (they warn; the racial lift for multi-class and dual-class)
is the ruleset's ([ADR 0041](adr/0041-ruleset.md) steps 2.2, 2.3 and 5).

## Creation (built)

The creation flow ([ADR 0034](adr/0034-onboarding-screens.md)) enters the values of a **new
character** (a list of class entries, a race, six ability scores, the figures, the optional
picks); everything else is derived, as for any character. Three terms carry what surrounds it:

- **Creation options**: what the server offers the form, read from the catalogue and the ruleset,
  never decided by the form. A class option lists a class with the races it admits (the
  ruleset's, [ADR 0041](adr/0041-ruleset.md)), its alignments, hit die and skill list; a race has an
  adjustment option (its **race** traits' ability adjustments), a language option and an identity
  option. The same ranges guard Create, so a value the form accepts is one Create accepts. A set of
  scores that leaves a class under its **ability** minimum is reported as that class's unmet
  abilities.
- **Race identity**: the height, weight and age rows of a **race**; the creation rolls the new
  character's figures from them, and a figure outside the row's range warns instead of refusing.
- **Ability score method**: one of the six rolling methods. A method gives totals (score rolls)
  and says how the player assigns them to the **ability scores**; a roll is a breakdown, one value
  per die, and the stored scores are the assigned totals.

Skill points, **Exceptional Strength** and the score in effect are not creation terms: they are the
character's own, entered or derived as described above.

## Rolls, effects and spells (built)

A roll answers with a **breakdown**; the terms below are its parts and the data behind them.

- **Modifier**: a labelled bonus or penalty with its kind. The **aggregate** of buffs and item
  powers feeds the breakdown as **contributions** (additive) and **factors** (multiplicative); a
  **situational** modifier is the only one the player types in. A **dice roll** is the thrown dice
  of one formula, in order, with the total.
- **Damage**: an attack's is the weapon's dice plus **damage terms**; a spell's is **spell effect
  data**, one of four shapes (dice, a table by caster level, parts with their own save, steps),
  rolled by a **cast** at the caster level.
- **Duration** and **end effect**: a spell's effect entry gives its duration and may list end
  effects, each applied once when the buff row ends by one of its end causes; the **end result**
  reports the effects rolled and the HP before and after (the ledger caps a heal at max HP).
- **Cast-time heal**: a heal spell's effect entry gives dice rolled at the caster level, or every lost
  hit point; a **cast** or a spell received on its bearer heals through the cast entry's own HP
  delta (capped at max HP, one undo), and a cast on someone else only rolls and shows it.
- **Level-up**: a **pending level** is taken into a **taken level**, with the **level grants**
  (slots and skill points) it gives beyond hit points; the **XP table** places each level cell
  against the sheet's level, and the **level limits** of a race cap what a class entry may reach.
- **Spell** reference data: the **area of effect** and **components** as the book words them;
  a **free spell** is a level's grant to the **spellbook**. The preparation limit of a **spell
  slot** and the learning limits of the spellbook are different rules that happen to share the
  word "limit".
- **Received spell**: the recipient chooses between rolling in the app and supplying the caster's
  totals. A **roll prompt** identifies a dice formula in the effect at the chosen caster level and
  mode. Entered totals use the same resolution and recording path as in-app rolls.
- **Language**: a character's languages are catalogue codes, the race's native one first, each
  other costing a non-weapon slot (**proficiency slot**); a **proficiency crossover** is a
  Table 38 row of the groups a class learns at the table's cost.
- **Equipment**: a **shield** and **weapon versus armour** are catalogue rows; an **AC override**
  is the one AC the player sets by hand. A bow possession may carry a **Strength rating**, which
  makes it a **strength bow**: its attacks take Strength's bonus up to the rating (the lower of
  the archer's effective Strength and the rating); a Strength penalty applies to every bow, rated
  or not, and never to a crossbow.
- **Item ability** and **usage limit**: an item holds a list of item abilities, each with an id, an
  optional name and note, one usage limit (unlimited, per day, charges, with the item) and a list of
  effects (the dice effect: rolled and shown, applied to nothing; the heal effect: dice or the gap to max
  HP, applied to the character through the HP ledger as the use entry's own HP delta, capped at max HP; the buff effect: a name, rounds and the buffs' effects, put on the
  buff list through the buff service as a hand-made buff, in the use's entry, so one undo pops it; the
  spell effect: a spell and a caster level 1 to 30, applied through the cast service's one effect path
  (the cast's mechanics, no slot, no failure roll, no casting-time initiative) in the use's transaction,
  its asks answered by effect index in the use's body, its snapshots and HP in the use's entry, so one
  undo pops them and a failure rolls the whole use back).
  An item not yet
  converted from its behaviour has no list (NULL); one converted with none has an empty list. An item
  power is a different thing: passive, on while the item is worn, with no limit. **Use acts on an
  ability** in one transaction: it pays the limit by its kind (a refusal, `exhausted`, changes
  nothing), runs the effects in order and writes one `item_use` entry whose snapshot holds the whole
  item, so undo and redo restore the counter (or a potion or scroll the use removed); in combat it
  corrects the round's initiative (Table 56 by magic kind, a scroll by its spell's casting time, any
  other category by the miscellaneous row). The long rest refills per-day abilities. An item whose
  counter is an ability's is one object (its count is 1); the inventory's minus on a stock is a
  separate spend-one, with no ability and no initiative.
  [ADR 0049](adr/0049-item-abilities.md) steps 2, 4 to 7, 9, 10, 12, 15 and 18.

## Ruleset and house rules

A **ruleset** is the set of rules a game plays by: the books' rules plus the table's **house
rules**. Each house rule is a typed **house rule setting** of the ruleset
([ADR 0041](adr/0041-ruleset.md) step 2): the crit table ([ADR 0001](adr/0001-critical-hits.md)),
the racial lift for multi-class and dual-class, the weapon lift for a multi-class character's
blunt-only entry (ADR 0042 step 16.1), the level limits mode (`warn`) and the success
effects of proficiencies (Tumbling). They belong to the ruleset (stored since the ruleset
backend; the Ruleset screen is built for admins; the multi-class rules that read the lift are later), and a
character reads them through a resolver (character to ruleset). One default ruleset exists, used
by every character, until a game points at its own.

```mermaid
flowchart LR
    B["Book rules (catalogue)"] --> R["Ruleset"]
    H["House rules"] --> R
    R -->|"rules a roll reads"| C["Character"]
    G["Game (future)"] -->|"plays by"| R
```

An admin edits the ruleset; the edit is audited but is not a character action (no undo, not in
a journal; [ADR 0041](adr/0041-ruleset.md) step 7). A logged outcome keeps the setting it used.

A house rule overrides a book rule by name; it does not fork the catalogue. A character is
independent of a game, so one character can sit in a game later without changing.

## Game, campaign, session, party (future)

A **game** (or **campaign**; the words are not settled apart) has one ruleset, one **party**
(the characters adventuring together) and many **game sessions** (evenings of play). None exists
in the code. The login **session** ([ADR 0029](adr/0029-users-login-and-access.md) step 4) is
unrelated and keeps the word.

The action log ([ADR 0007](adr/0007-hp-ledger.md)) belongs to a character today; whether a game
log sits above it is open.

## Psionics

```mermaid
erDiagram
    CLASS_ENTRY ||--o| PSP_POOL : "psionics kind grants"
    CLASS_ENTRY ||--o{ PSIONIC_PICK : "picks within Table 4"
    PSIONIC_PICK }o--|| DISCIPLINE : "a discipline, or a power of one"
    DISCIPLINE ||--o{ POWER : holds
    POWER ||--o{ POWER_CHECK : "rolled by"
    POWER_CHECK ||--o| MAINTAINED_POWER : "a success of a maintainable power puts"
    PSP_POOL ||--o{ ACTION_ENTRY : "psp_delta on any entry"
```

A **psionicist** ([ADR 0043](adr/0043-psionics.md)) is a class definition whose `psionics`
feature kind grants, on its class entry, a **PSP** pool and **picks**: disciplines (the first is
the **primary discipline**), powers (a **science** or a **devotion** of a discipline) and relearns,
within the entry's Table 4 allowance. The pool is a maximum plus the PSP deltas of the action log,
as HP is: a **power check** spends the **initial cost** (half on a failure), a maintained power is
a buff row whose **maintenance cost** Next Round and passing time charge, and recovery and the long
rest give PSPs back, capped at the maximum. A power's effect is buff data of the existing kinds or
text. The check is a roll with a breakdown like any other ([ADR 0014](adr/0014-skill-checks.md)
for the shape). Psionic combat ([ADR 0044](adr/0044-psionic-combat.md)): a defence mode is a buff
row too, a **raised defence** for the round or a **standing defence** kept at no cost, and the
**current defence** is the raised one, else the standing one; a **psychic contest** decides an
attack mode's check against a defence mode's. The **opponent** is the request's (a target label and what the DM tells), never stored; won contests against a closed mind make **tangents**, and the third **contact**, buff rows keyed by the target and charged 1 PSP a round. Attack modes and the contact power are later rounds.

## What computes what

| Figure | Inputs | Where |
|---|---|---|
| Level, target level | class entry, its XP share | [ADR 0015](adr/0015-experience.md), [ADR 0030](adr/0030-classes-and-races.md) steps 3 and 7, [ADR 0042](adr/0042-multi-class-and-dual-class.md) steps 5 and 7 |
| THAC0, saves | class group, level; the best of the class entries | [ADR 0002](adr/0002-attack-resolution.md), [ADR 0006](adr/0006-saving-throws.md), [ADR 0042](adr/0042-multi-class-and-dual-class.md) steps 8 and 9; owner `domain/saves`, [ADR 0046](adr/0046-derived-figures.md) step 3 |
| Magical defence adjustment (a mind-affecting save's `wisdom` modifier) | Wisdom, any class | [ADR 0006](adr/0006-saving-throws.md) step 9 |
| Spell immunities (`Derived.SpellImmunities`; a save or a spell received against one carries an `Immunity` and rolls nothing) | Wisdom, any class; the catalogue's Table 5 rows up to the score | [ADR 0006](adr/0006-saving-throws.md) step 10 |
| Spell slots | class, level, Wisdom or Intelligence | [ADR 0008](adr/0008-spell-slots-and-long-rest.md); the extra slots a spell grants are split by `domain/slots`, [ADR 0046](adr/0046-derived-figures.md) step 4 |
| Proficiency budget | class group, level, Intelligence | [ADR 0037](adr/0037-proficiencies.md); owner `domain/slots`, [ADR 0046](adr/0046-derived-figures.md) step 4 |
| Rogue skill percentages, per skill set | the set's skill points, race, Dexterity, skill armour | [ADR 0014](adr/0014-skill-checks.md), [ADR 0030](adr/0030-classes-and-races.md), [ADR 0040](adr/0040-classes-are-data.md) step 3.5 |
| A roll's modifiers | the aggregate of buffs and item powers | [ADR 0004](adr/0004-buffs.md) step 11 |
| Current HP | the action log | [ADR 0007](adr/0007-hp-ledger.md) |
| PSP maximum, current PSPs | Wisdom, Intelligence, Constitution, the psionicist entry's level; the action log | [ADR 0043](adr/0043-psionics.md) steps 4 and 5 |
| Power score | the power's ability and modifier, relearns, adjustments | [ADR 0043](adr/0043-psionics.md) step 10 |
| Power effect | a power's buff effect keys, applied while it is maintained (catalogue data, format 21) | [ADR 0043](adr/0043-psionics.md) step 17 |

## Ambiguities resolved

- **Multi-class vs dual-class.** The books: multi-class is several classes from the start,
  dual-class is leaving one for another (the French PHB says _multi-classé_ and _classes
  successives_). The user's words (2026-10-21) were "dual" for the first and "serial" for the
  second. Both are noted in the glossary; the project's terms are the book's. "Dual" alone and
  "serial" are avoided in anything new.
- **The thief in the table's game** is multi-class, not dual-class (user, 2026-10-21).
- **Level.** Alone it means the realized level. With several class entries it is the level of one
  entry.
- **Session.** A login session ([ADR 0029](adr/0029-users-login-and-access.md)) and a game session
  are different things; the second is always "game session".
- **Game vs campaign.** Not settled apart; both words are listed in the glossary as one term.
- **Power.** A class feature is not a power; "power" belongs to psionics, and to an item power
  in [ADR 0016](adr/0016-inventory.md), which is an effect an item carries.
- **Discipline vs school.** A discipline is psionic, a school is a wizard spell grouping.
- **Specialist vs specialization.** A **specialist wizard** is a class (ADR 0050); **weapon
  specialization** is a fighter's per-weapon pick (ADR 0037). An **extra slot** is one a spell grants
  (ADR 0008 step 9); a **school slot** is the specialist's one more per spell level.
- **Primary / active class.** The code's `classes.Primary`, the web's `primaryClass` and
  `primaryLevel` and the phrase "first active class entry" are one thing: the **primary class
  entry**. A rename of the web helpers to the glossary word is a follow-up the user picks.
- **Skill set vs kind of skill.** A **skill set** is a `rogue_skills` feature's list and the
  points entered for it; `skillsvc.Kind` (`proficiency`, `bardSkill`, `thiefSkill`) is the **check
  kind**, what a roll is judged as. They are not synonyms.
- **A skill's description belongs to the pair (set, skill).** The catalogue's `SkillDescription` rows are
  keyed by `SkillPair`: a character with two sets that share a skill (the thief/bard's Pick Pockets)
  reads each set's own text. Nothing in game state refers to a description (ADR 0037 step 19.6).
- **Same name, other thing.** `authsvc.Identity` (a login claim) is no **race identity**;
  `authsvc.Language` (the mail language of an invite) is no **language**; `ruletablesvc.Crossover`
  (Table 38) is no dual-class **crossover**; `prepsvc.LevelLimit` and `spellbook.Limits` are no
  race **level limits**. The four interfaces named `Rules` (derivation, combat, creation rolls,
  level-up) read rule tables and are no concept.
- **Where the house rules live.** In a ruleset, not on the character (user, 2026-10-21).
