# AIP-160 filter syntax specification

[AIP-160] defines the filtering language that Google APIs use in list requests.
It describes the language with prose and with a grammar in _Extended Backus-Naur
form_ (_EBNF_), the [`ebnf-filtering.txt`][EBNF grammar] file. It leaves open
several points that decide whether a filter is valid and what its parts are:
which characters are whitespace, which escapes a string accepts, where a TEXT
ends, and what a hyphen does. This document settles those points with rules. It
is the reference for the Go and TypeScript parsers in this repository and for
the [conformance tests](../conformance/README.md).

This specification is a draft. It covers the syntax of a filter: which filters
are valid, which tree and canonical form a valid filter has, and which error an
invalid filter has. The meaning of a filter is outside this specification. A
_checker_ decides the types of values, such as whether `-30` and `2.5` are
numbers, and an _evaluator_ decides what `:` and a wildcard match.

[AIP-160]: https://google.aip.dev/160
[EBNF grammar]: https://google.aip.dev/assets/misc/ebnf-filtering.txt

<a id="about"></a>

## About the rules

Each rule has an identifier, such as `TOKEN-4`, a statement, a reason, and
examples. Tests and discussions cite a rule by its identifier, so an identifier
never moves to another rule.

The rules follow four principles, in this order:

1.  Where the text of AIP-160 or its grammar is clear, it decides.
2.  Where AIP-160 is silent and the existing parsers agree, the rule follows
    them.
3.  Where AIP-160 is silent and the existing parsers disagree, the rule makes
    the input an error.
4.  A rule names its characters. No rule depends on a function of one
    programming language, such as `unicode.IsSpace` in Go or `\s` in JavaScript,
    because the two disagree.

Where a rule departs from a principle, its reason says why.

The reasons compare the rules with three existing parsers: the package
`filtering` of [einride/aip-go] at version 0.87.0, and the Go parser in
`common/data/aip160` and the TypeScript parser in
`milo/ui/src/fleet/utils/aip160` of [LUCI] at commit `b1b4b0e`. LUCI means both
LUCI parsers where they behave the same. LUCI TypeScript also has a printer, in
the same directory.

[einride/aip-go]: https://github.com/einride/aip-go
[LUCI]: https://github.com/luci/luci-go

<a id="terms"></a>

## Terms and notation

The rules use the names of the grammar and a few names of their own:

Name        | Meaning
----------- | -----------------------------------------------------------------------------------------------------------
Character   | A Unicode scalar value, as [CHAR-1](#char-1) describes. Lengths and positions count characters.
Whitespace  | A run of the characters of [CHAR-2](#char-2). The grammar calls it `WS`.
TEXT        | A bare word, as [TOKEN-3](#token-3) defines it.
STRING      | A quoted value, as [STRING-1](#string-1) defines it.
Value       | A TEXT or a STRING.
Keyword     | `AND`, `OR`, or `NOT`.
Comparator  | One of the operators of [TOKEN-2](#token-2), such as `=` or `:`.
Restriction | A member or a call, optionally followed by a comparator and an argument, such as `a = 42`.
Member      | A value and the fields after it, such as `a.b.c`.
Call        | A function name and its arguments, such as `cohort(request.user)`. The grammar calls it a function.
Argument    | What follows the comparator of a restriction, or an item in the argument list of a call.
Group       | An expression in parentheses. The grammar calls it a composite.
Term        | A restriction or a group, with an optional negation before it.
Sequence    | Two or more parts with whitespace between them, such as `a b`. Each part is a term or terms joined by `OR`.

A valid filter has a tree, as [Trees](#trees) describes, and a canonical form,
as [Canonical form](#canonical-form) describes. An invalid filter has an error,
as [Errors](#errors) describes.

In the examples, a filter appears in code font. Inside a filter, `<SP>`,
`<TAB>`, `<LF>`, and `<CR>` stand for a space, a tab, a line feed, and a
carriage return, and `<U+00A0>` stands for the character with that code point.
In the Result column, an error code and a span, such as `UNTERMINATED_STRING`
from 4 to 8, mark an invalid filter. _Same as_ names another filter whose tree
has the same nodes, possibly at other positions. Any other result describes the
tree in words. In the examples of the canonical form, a Canonical form column
takes the place of the Result column.

<a id="characters"></a>

## Characters

These rules decide which characters a filter can contain and which of them are
whitespace.

<a id="char-1"></a>

### CHAR-1: Unicode scalar values

A filter is a sequence of Unicode scalar values, which are the code points from
`U+0000` to `U+10FFFF` other than the surrogates `U+D800` to `U+DFFF`. Any other
input is an error. In Go, that is a string with invalid UTF-8, and in
TypeScript, a string with a lone surrogate.

Reason: Invalid UTF-8 and lone surrogates have no meaning in Unicode, and Go and
JavaScript represent them in different ways, so the two parsers cannot give
such input the same meaning. The einride/aip-go parser rejects invalid UTF-8.
LUCI Go accepts it and keeps the bytes, and LUCI TypeScript accepts a lone
surrogate.

Filter                     | Result
-------------------------- | ------------------------------
The bytes `61 FF 62` in Go | `INVALID_ENCODING` from 1 to 2
`a<U+D800>b` in TypeScript | `INVALID_ENCODING` from 1 to 2
`a<U+1F600>b`              | One TEXT

<a id="char-2"></a>

### CHAR-2: Whitespace

The whitespace characters are `U+0020` (space), `U+0009` (tab), `U+000A` (line
feed), and `U+000D` (carriage return). Whitespace is a run of one or more of
them.

Reason: The grammar uses `WS` without a definition. These four characters are
the only ones that all three existing parsers treat as whitespace.

Filter               | Result
-------------------- | -----------------
`a<TAB>b`            | Same as `a b`
`a<CR><LF>AND<TAB>b` | Same as `a AND b`

<a id="char-3"></a>

### CHAR-3: Other space characters

Outside a STRING, every other space character is an error: `U+000B`, `U+000C`,
`U+0085`, `U+00A0`, `U+1680`, `U+2000` to `U+200A`, `U+2028`, `U+2029`,
`U+202F`, `U+205F`, `U+3000`, and `U+FEFF`. These are the characters of the
Unicode `White_Space` property other than the four of [CHAR-2](#char-2), and
`U+FEFF`, which JavaScript also treats as whitespace. Inside a STRING,
[STRING-4](#string-4) applies.

Reason: The existing parsers read these characters in two ways. The
einride/aip-go parser and LUCI TypeScript read `a<U+00A0>b` as a sequence of two
terms, and LUCI Go reads it as one TEXT. This rule follows principle 3. The
error also shows the user a character that is hard to see, such as a no-break
space in text copied from a webpage.

Filter             | Result
------------------ | ------------------------------------------------------------
`a<U+00A0>b`       | `INVALID_CHARACTER` from 1 to 2
`a<U+3000>b`       | `INVALID_CHARACTER` from 1 to 2
`<U+FEFF>a`        | `INVALID_CHARACTER` from 0 to 1
`a = "a<U+00A0>b"` | A restriction whose argument is a STRING of three characters

<a id="char-4"></a>

### CHAR-4: Control characters

Outside a STRING, a control character is an error: `U+0000` to `U+001F` other
than tab, line feed, and carriage return, and `U+007F` to `U+009F`.

Reason: A control character has no visible form, so a user cannot see one in a
filter. Together with [STRING-4](#string-4), this rule keeps every control
character out of a filter, except tab, line feed, and carriage return as
whitespace. All three existing parsers accept `U+0000` inside a TEXT, so this
rule departs from principle 2.

Filter       | Result
------------ | -------------------------------
`a<U+0000>b` | `INVALID_CHARACTER` from 1 to 2
`a<U+007F>`  | `INVALID_CHARACTER` from 1 to 2
`a<U+0085>b` | `INVALID_CHARACTER` from 1 to 2

<a id="char-5"></a>

### CHAR-5: Other characters

Every other character is ordinary. That includes the format characters, such as
`U+200B` (zero width space), `U+200C` (zero width non-joiner), and `U+202E`
(right-to-left override), and `U+FFFD` (replacement character).

Reason: Some languages need format characters inside words. Persian, for
example, writes `U+200C` inside words. All three existing parsers accept
`U+200B` inside a TEXT. The einride/aip-go parser rejects `U+FFFD` inside a
TEXT, because its lexer treats that character as a sign of invalid UTF-8. That
looks like a side effect of the implementation, so this rule departs from
principle 3.

Filter       | Result
------------ | --------
`a<U+200B>b` | One TEXT
`a<U+200C>b` | One TEXT
`a<U+FFFD>b` | One TEXT

<a id="tokens"></a>

## Tokens

These rules split the text outside a STRING into tokens: whitespace,
punctuation, comparators, TEXT, and keywords.

<a id="token-1"></a>

### TOKEN-1: Delimiters

The characters `(`, `)`, `,`, `.`, `=`, `:`, `<`, `>`, and `!` are never part of
a TEXT. Each of them is a token of its own or part of a comparator. A `!` is an
error unless `=` follows it directly.

Reason: The grammar uses these characters for the tokens `LPAREN`, `RPAREN`,
`COMMA`, and `DOT` and for the comparators, and its comment on TEXT excludes
`.`. The einride/aip-go parser and LUCI Go read them this way. Outside `!=`, a
`!` has no meaning in the grammar.

Filter | Result
------ | ---------------------------------
`a.b`  | The member `a` with the field `b`
`a!=b` | Same as `a != b`
`!a`   | `INVALID_CHARACTER` from 0 to 1
`a!b`  | `INVALID_CHARACTER` from 1 to 2

<a id="token-2"></a>

### TOKEN-2: Comparators

The comparators are `=`, `!=`, `<`, `<=`, `>`, `>=`, and `:`. Where two
comparators start at the same character, the longer one wins, so `<=` is one
comparator. A comparator has no whitespace inside it: `< =` is `<` and then `=`.

Reason: The grammar lists these seven comparators, and all three existing
parsers read them this way.

Filter     | Result
---------- | --------------------------------------
`a <= 42`  | A restriction with the comparator `<=`
`a>=42`    | Same as `a >= 42`
`a < = 42` | `UNEXPECTED_TOKEN` from 4 to 5
`a == 42`  | `UNEXPECTED_TOKEN` from 3 to 4

<a id="token-3"></a>

### TOKEN-3: TEXT

A TEXT starts with a character that is not whitespace, not a character of
[TOKEN-1](#token-1), and not a quote ([STRING-1](#string-1)). A `-` starts a
TEXT only where [NEG-6](#neg-6) allows it, and inside a TEXT it is ordinary
([TOKEN-4](#token-4)). A TEXT continues up to the next whitespace or character
of TOKEN-1, or to the end of the filter. Other punctuation is ordinary, such as
`/`, `*`, `@`, `+`, `[`, `]`, `{`, `}`, `;`, `#`, `%`, `~`, `^`, `?`, `$`, and
`&`. So is the backslash: a TEXT has no escapes.

Reason: The grammar describes a TEXT as a free-form set of characters without
whitespace or `.` in it. All three existing parsers treat the punctuation in
this rule as ordinary.

Filter | Result
------ | ----------------------------------
`a/b`  | One TEXT
`a*`   | One TEXT
`a[b]` | One TEXT
`a\b`  | One TEXT that contains a backslash

<a id="token-4"></a>

### TOKEN-4: Hyphens

Inside a TEXT, `-` is an ordinary character, so `a-b` is one TEXT. A `-` that
starts a token is the negation operator of [NEG-2](#neg-2), except at the start
of an argument, where [NEG-6](#neg-6) applies.

Reason: The grammar needs `-` only at the start of a term, and its comment on
TEXT excludes only whitespace and `.`. With this rule, a date such as
`2012-04-21` needs no quotes. LUCI reads hyphens this way. The einride/aip-go
parser makes every `-` a token of its own, so it rejects `a-b`.

Filter           | Result
---------------- | -----------------------------------------------------
`a-b`            | One TEXT
`a -b`           | Same as `a (-b)`
`-a-b`           | The negation of the TEXT `a-b`
`a < 2012-04-21` | A restriction whose argument is the TEXT `2012-04-21`

<a id="token-5"></a>

### TOKEN-5: Quotes inside a TEXT

Inside a TEXT, `"` and `'` are ordinary characters. Only a quote that starts a
token starts a STRING.

Reason: The grammar does not exclude quotes from a TEXT, and all three existing
parsers keep a quote that follows a letter inside the TEXT.

Filter | Result
------ | --------
`a'b`  | One TEXT
`a"b`  | One TEXT

<a id="token-6"></a>

### TOKEN-6: Keywords

`AND`, `OR`, and `NOT` are keywords. Where a TEXT would consist of exactly one
of these words, the token is the keyword instead, also at the end of a filter.
Keywords are case-sensitive, so `and` and `Not` are TEXT, and a longer word such
as `ANDa` is one TEXT. A keyword can be a field ([MEMBER-1](#member-1)) or a
function name ([CALL-1](#call-1)), but not a value ([MEMBER-2](#member-2)).

Reason: The grammar notes that `AND`, `OR`, and `NOT` are case-sensitive. The
einride/aip-go parser treats the three words as keywords everywhere. LUCI treats
one as a keyword only when whitespace follows it, so it reads `a AND` as a
sequence of `a` and the TEXT `AND`. The parsers disagree, so this rule makes
that filter an error.

Filter    | Result
--------- | ------------------------------------
`a AND b` | An `AND` of `a` and `b`
`a AND`   | `UNEXPECTED_TOKEN` from 2 to 5
`a and b` | A sequence of three TEXT values
`Not a`   | A sequence of the TEXT `Not` and `a`

<a id="token-7"></a>

### TOKEN-7: Numbers

Numbers have no tokens of their own. `42` and `20s` are TEXT, and `2.5` is the
member `2` with the field `5`. A checker reads a number from these parts when
the type of a field asks for one.

Reason: The grammar notes that a TEXT can represent a number, and it has no
number token. A number token would need a grammar that covers the literals of
AIP-160, such as `2.997e9`, `20s`, and `1.2s`. The einride/aip-go parser has
number tokens, and it rejects all three. LUCI has no number tokens.
[EXPR-5](#expr-5) keeps the parts of `2.5` next to each other.

Filter        | Result
------------- | ---------------------------------------------------------------------
`2.5 >= 2.4`  | A restriction between the members `2.5` and `2.4`
`a = 2.997e9` | A restriction whose argument is the member `2` with the field `997e9`
`a = 20s`     | A restriction whose argument is the TEXT `20s`
`a = 1.2s`    | A restriction whose argument is the member `1` with the field `2s`

<a id="strings"></a>

## Strings

These rules decide where a STRING starts and ends and which value it has.

<a id="string-1"></a>

### STRING-1: Quotes

A `"` or `'` that starts a token starts a STRING. The STRING ends at the next
quote of the same kind that a backslash does not escape. Inside it, the other
kind of quote is an ordinary character.

Reason: AIP-160 uses both kinds of quotes in its examples, such as `a > "foo"`
and `msg != 'hello'`. The einride/aip-go parser reads both. LUCI reads only `"`,
so it compares `msg` with the TEXT `'hello'`, quotes included.

Filter           | Result
---------------- | ------------------------------------------------------------------
`msg != 'hello'` | A restriction whose argument is the STRING `hello`
`a > "foo"`      | A restriction whose argument is the STRING `foo`
`a = '"'`        | A restriction whose argument is the STRING `"`
`-file:".java"`  | The negation of a restriction whose argument is the STRING `.java`

<a id="string-2"></a>

### STRING-2: Escapes

A backslash in a STRING starts an escape. Both kinds of STRING accept these
escapes:

Escape                           | Character
-------------------------------- | -----------------------------------------------------------------
`\\`                             | Backslash
`\"`                             | Double quote
`\'`                             | Single quote
`\b`                             | Backspace, `U+0008`
`\f`                             | Form feed, `U+000C`
`\n`                             | Line feed, `U+000A`
`\r`                             | Carriage return, `U+000D`
`\t`                             | Tab, `U+0009`
`\u` and four hexadecimal digits | The character with that code point, such as `U+00E9` for `\u00e9`

A `\u` escape has exactly four hexadecimal digits. A hexadecimal digit is one of
the characters `0` to `9`, `a` to `f`, and `A` to `F`. The other characters with
the Unicode `Hex_Digit` property, such as `U+FF11`, are not hexadecimal digits.

Reason: AIP-160 defines no escapes. These are the eight escapes that all three
existing parsers accept, and `\'`, which a STRING in single quotes needs and
einride/aip-go accepts.

Filter           | Result
---------------- | ------------------------------------------------------
`a = "a\"b"`     | A restriction whose argument is the STRING `a"b`
`a = 'a\'b'`     | A restriction whose argument is the STRING `a'b`
`a = "\u00E9"`   | A restriction whose argument is the STRING of `U+00E9`
`a = "\u0041BC"` | A restriction whose argument is the STRING `ABC`

<a id="string-3"></a>

### STRING-3: Other escapes

Any other escape is an error, and so is a `\u` escape for a surrogate, `U+D800`
to `U+DFFF`. A character outside the Basic Multilingual Plane appears in a
STRING as itself.

Reason: The existing parsers disagree on every other escape. For example, `\xff`
is the character `U+00FF` in einride/aip-go and the byte `0xFF` in LUCI Go, and
LUCI TypeScript rejects it. Only LUCI TypeScript accepts a surrogate pair such
as `\ud83d\ude00`. This rule follows principle 3.

Filter               | Result
-------------------- | -------------------------------------------------------
`a = "\x41"`         | `INVALID_ESCAPE` from 5 to 7
`a = "\U0001F600"`   | `INVALID_ESCAPE` from 5 to 7
`a = "\ud83d\ude00"` | `INVALID_ESCAPE` from 5 to 11
`a = "\*"`           | `INVALID_ESCAPE` from 5 to 7
`a = "\u00g0"`       | `INVALID_ESCAPE` from 5 to 9
`a = "<U+1F600>"`    | A restriction whose argument is the STRING of `U+1F600`

<a id="string-4"></a>

### STRING-4: Raw characters in a STRING

A raw control character in a STRING is an error: `U+0000` to `U+001F` and
`U+007F` to `U+009F`. That includes tab, line feed, and carriage return, which a
STRING writes as `\t`, `\n`, and `\r`. Every other character can appear raw,
including `U+00A0` and the other space characters of [CHAR-3](#char-3) that are
not control characters.

Reason: JSON has this rule for `U+0000` to `U+001F`, and LUCI TypeScript follows
it, because it decodes a STRING with `JSON.parse`. This rule extends it to
`U+007F` to `U+009F`, so that no part of a filter holds a raw control character
([CHAR-4](#char-4)). The einride/aip-go parser accepts raw control characters in
a STRING, and LUCI Go rejects a raw line feed. The cost is that a raw tab
between quotes is an error, and the user writes `\t` instead.

Filter             | Result
------------------ | ------------------------------------------------------------
`a = "a<TAB>b"`    | `INVALID_CHARACTER` from 6 to 7
`a = "a<U+0085>b"` | `INVALID_CHARACTER` from 6 to 7
`a = "a<U+00A0>b"` | A restriction whose argument is a STRING of three characters

<a id="string-5"></a>

### STRING-5: Unterminated STRING

A STRING without its closing quote is an error.

Reason: The existing parsers disagree. The einride/aip-go parser rejects such a
filter, and LUCI reads a `"` without a closing quote as part of a TEXT. This
rule follows principle 3.

Filter     | Result
---------- | ---------------------------------
`a = "foo` | `UNTERMINATED_STRING` from 4 to 8
`a = 'foo` | `UNTERMINATED_STRING` from 4 to 8

<a id="string-6"></a>

### STRING-6: Adjacent STRING values

Two STRING values do not join, and a doubled quote is not an escape. A STRING
and a TEXT do not join either.

Reason: The grammar has no way to join values, and [EXPR-2](#expr-2) asks for
whitespace between the parts of a sequence. The einride/aip-go parser rejects
the first three filters of the examples. LUCI reads `"a""b"` as a sequence of
two STRING values.

Filter    | Result
--------- | -------------------------------
`"a""b"`  | `UNEXPECTED_TOKEN` from 3 to 6
`'a''b'`  | `UNEXPECTED_TOKEN` from 3 to 6
`"a"b`    | `UNEXPECTED_TOKEN` from 3 to 4
`"a" "b"` | A sequence of two STRING values

<a id="string-7"></a>

### STRING-7: STRING values in the tree

The tree keeps a STRING apart from a TEXT, also where the STRING is the value or
a field of a member. A STRING holds its value with each escape replaced by its
character.

Reason: The difference matters after parsing. The grammar says that a STRING can
contain a wildcard `*`, and a TEXT can name a field or stand for a number. The
einride/aip-go parser drops the quotes of a member part, so it reads `"a".b`
like `a.b`.

Filter      | Result
----------- | ------------------------------------------------
`a = "foo"` | A restriction whose argument is the STRING `foo`
`a = foo`   | A restriction whose argument is the TEXT `foo`
`"a".b`     | A member whose value is the STRING `a`
`a."b"`     | A member whose field is the STRING `b`

<a id="expressions"></a>

## Expressions

These rules decide how terms combine and where whitespace goes.

<a id="expr-1"></a>

### EXPR-1: Precedence

`OR` binds tighter than a sequence, and a sequence binds tighter than `AND`.

Reason: The grammar builds an expression from sequences joined by `AND`, and a
sequence from parts that are terms joined by `OR`. AIP-160 notes that this order
differs from most programming languages. All three existing parsers follow it.

Filter                       | Result
---------------------------- | --------------------------------------
`a AND b OR c`               | Same as `a AND (b OR c)`
`a b AND c AND d`            | Same as `(a b) AND c AND d`
`New York Giants OR Yankees` | Same as `New York (Giants OR Yankees)`

<a id="expr-2"></a>

### EXPR-2: Whitespace in a sequence

The parts of a sequence need whitespace between them.

Reason: The grammar puts `WS` between the parts of a sequence. The
einride/aip-go parser agrees, and LUCI reads `(a)(b)` as a sequence.

Filter    | Result
--------- | ------------------------------
`(a)(b)`  | `UNEXPECTED_TOKEN` from 3 to 4
`(a)b`    | `UNEXPECTED_TOKEN` from 3 to 4
`(a) (b)` | Same as `a b`

<a id="expr-3"></a>

### EXPR-3: Whitespace around the `AND` and `OR` keywords

`AND` and `OR` need whitespace on both sides.

Reason: The grammar writes `WS AND WS` and `WS OR WS`. The einride/aip-go parser
agrees, and LUCI reads `(a)AND(b)` as a sequence with the TEXT `AND` in the
middle.

Filter        | Result
------------- | ------------------------------
`(a)AND(b)`   | `UNEXPECTED_TOKEN` from 3 to 6
`(a)OR (b)`   | `UNEXPECTED_TOKEN` from 3 to 5
`(a) AND (b)` | Same as `a AND b`

<a id="expr-4"></a>

### EXPR-4: Optional whitespace

Whitespace is optional around a comparator, around `,`, after `(`, and before
`)`.

Reason: The grammar notes that restrictions are not whitespace sensitive, and
its own example `package=com.google` has no whitespace around `=`. LUCI accepts
whitespace inside a group. The einride/aip-go parser accepts it after `(` and
inside the parentheses of a call, and it rejects it only before the `)` of a
group. That looks like a side effect of the implementation, so this rule departs
from principle 3.

Filter                          | Result
------------------------------- | ------------------------------------
`package=com.google`            | Same as `package = com.google`
`( a )`                         | Same as `a`
`regex( m.key , '^.*prod.*$' )` | Same as `regex(m.key, '^.*prod.*$')`

<a id="expr-5"></a>

### EXPR-5: No whitespace around a dot

A `.` has no whitespace on either side.

Reason: The grammar puts no `WS` around `DOT`. The rule also keeps the parts of
a number such as `2.5` next to each other, so that a checker can read them as
one number ([TOKEN-7](#token-7)). The einride/aip-go parser agrees, and LUCI
accepts `a . b`.

Filter  | Result
------- | ---------------------------------
`a.b`   | The member `a` with the field `b`
`a . b` | `UNEXPECTED_TOKEN` from 2 to 3
`a. b`  | `UNEXPECTED_TOKEN` from 2 to 3
`a .b`  | `UNEXPECTED_TOKEN` from 2 to 3

<a id="expr-6"></a>

### EXPR-6: Empty filter

The empty filter is valid and has no expression. A parser ignores whitespace at
the start and at the end of a filter, so a filter of only whitespace is the same
as the empty filter.

Reason: The grammar starts with `filter: [expression]` and notes that a filter
is possibly empty. LUCI accepts a filter of only whitespace. The parser of
einride/aip-go rejects both, but its function `ParseFilterString` returns an
empty filter for the empty string without calling the parser, so through that
function, only a filter of whitespace fails. That looks like a side effect of
the implementation, so this rule departs from principle 3.

Filter           | Result
---------------- | -------------------------
The empty filter | Valid, with no expression
`<SP>`           | Same as the empty filter
`<TAB>a<LF>`     | Same as `a`

<a id="expr-7"></a>

### EXPR-7: One comparator

A restriction has at most one comparator, and its left side is a member or a
call, not a group.

Reason: The grammar defines a restriction as a comparable, optionally followed
by a comparator and an argument, and a comparable as a member or a function. All
three existing parsers reject `a = b = c` and `(a) = b`.

Filter      | Result
----------- | -------------------------------------------------
`a = b = c` | `UNEXPECTED_TOKEN` from 6 to 7
`(a) = b`   | `UNEXPECTED_TOKEN` from 4 to 5
`a.b > 42`  | A restriction whose left side is the member `a.b`

<a id="expr-8"></a>

### EXPR-8: Arguments of a restriction

The argument of a restriction is a member, a call, or a group. Anything after
the argument belongs to the surrounding expression, so `a = b c` is a sequence
of `a = b` and `c`.

Reason: The grammar defines an argument as a comparable or a composite. AIP-160
adds that the right side of a comparison accepts only literals and logical
operators, which is a matter for a checker.

Filter                                       | Result
-------------------------------------------- | ------------------------------------------------------
`a = (b OR c)`                               | A restriction whose argument is an `OR` of `b` and `c`
`experiment.rollout <= cohort(request.user)` | A restriction whose argument is a call of `cohort`
`a = b c`                                    | Same as `(a = b) c`

<a id="expr-9"></a>

### EXPR-9: Empty groups

A group needs an expression inside its parentheses.

Reason: The grammar defines a composite as an expression in parentheses, and an
expression is not empty. All three existing parsers reject `()`.

Filter   | Result
-------- | ------------------------------
`()`     | `UNEXPECTED_TOKEN` from 1 to 2
`( )`    | `UNEXPECTED_TOKEN` from 2 to 3
`a = ()` | `UNEXPECTED_TOKEN` from 5 to 6

<a id="negation"></a>

## Negation

These rules decide what `NOT` and `-` negate.

<a id="neg-1"></a>

### NEG-1: The `NOT` keyword

`NOT` negates the restriction or group after it when whitespace follows it.
`NOTa` is one TEXT.

Reason: The grammar writes `NOT WS` and notes that at least one whitespace must
follow `NOT`. All three existing parsers agree.

Filter         | Result
-------------- | --------------------------------------
`NOT a`        | The negation of `a`
`NOT (a OR b)` | The negation of an `OR` of `a` and `b`
`NOTa`         | One TEXT
`NOT`          | `UNEXPECTED_TOKEN` from 0 to 3

<a id="neg-2"></a>

### NEG-2: The minus sign

`-` negates the restriction or group that follows it directly. With whitespace
after the `-`, the filter is an error.

Reason: The grammar writes `MINUS` with no `WS` after it. The einride/aip-go
parser agrees. LUCI accepts whitespace after the `-`, but a TODO comment in the
LUCI Go parser names `- 30` as input that it accepts and should reject.

Filter          | Result
--------------- | ------------------------------
`-a`            | The negation of `a`
`-file:".java"` | The negation of a restriction
`- a`           | `UNEXPECTED_TOKEN` from 1 to 2

<a id="neg-3"></a>

### NEG-3: At most one negation in a term

A term has at most one negation. A group starts a new term, so a negation inside
a group can follow another negation.

Reason: The grammar allows one `NOT WS` or `MINUS` before a restriction or a
group. All three existing parsers reject `--a` and `NOT -a`.

Filter        | Result
------------- | -----------------------------------
`--a`         | `UNEXPECTED_TOKEN` from 1 to 2
`NOT NOT a`   | `UNEXPECTED_TOKEN` from 4 to 7
`NOT -a`      | `UNEXPECTED_TOKEN` from 4 to 5
`-NOT a`      | `UNEXPECTED_TOKEN` from 1 to 4
`NOT (NOT a)` | The negation of the negation of `a`
`-(-a)`       | The negation of the negation of `a`

<a id="neg-4"></a>

### NEG-4: Scope of a negation

A negation covers the whole restriction after it, so `-a = b` negates `a = b`.
It binds tighter than `OR`.

Reason: In the grammar, a term negates a simple expression, and a restriction is
a simple expression. The example `-file:".java"` of the grammar negates the
restriction `file:".java"`. All three existing parsers agree.

Filter       | Result
------------ | ----------------------
`-a = b`     | Same as `-(a = b)`
`NOT a = b`  | Same as `NOT (a = b)`
`NOT a OR b` | Same as `(NOT a) OR b`

<a id="neg-5"></a>

### NEG-5: Negative numbers in a term

At the start of a term, `-30` is the negation of the TEXT `30`. The tree records
whether a negation uses `NOT` or `-`, so a checker can read `-30` as a negative
number.

Reason: The grammar gives `-30` as its example of a negation. Because the tree
records the operator, a checker can tell `-30` from `NOT 30`. LUCI also reads
`-30` as a negation, and einride/aip-go reads it as a number.

Filter   | Result
-------- | -------------------------------------------------
`-30`    | The negation of the TEXT `30`, written with `-`
`NOT 30` | The negation of the TEXT `30`, written with `NOT`

<a id="neg-6"></a>

### NEG-6: Hyphens in an argument

An argument can start with `-` when one of the digits `0` to `9` follows the `-`
directly. The `-` is then the first character of a TEXT, so in `a = -30` the
argument is the TEXT `-30`. Any other `-` at the start of an argument is an
error, also before a digit of another script, such as the Arabic-Indic digit
`U+0663`.

Reason: The grammar allows no negation in an argument. Without this rule, a
filter could compare with a negative number only in quotes or in a group, as in
`a = (-30)`. The einride/aip-go parser accepts `a = -30` and reads a number, and
LUCI rejects it, so this rule departs from principle 3. This rule accepts the
negative numbers in the tests of einride/aip-go with the least change to the
grammar.

Filter          | Result
--------------- | ------------------------------------------------------------------
`a = -30`       | A restriction whose argument is the TEXT `-30`
`a >= -2.4`     | A restriction whose argument is the member `-2` with the field `4`
`call(-1)`      | A call whose argument is the TEXT `-1`
`a = (-30)`     | A restriction whose argument is the negation of the TEXT `30`
`a = -b`        | `UNEXPECTED_TOKEN` from 4 to 5
`a = - 30`      | `UNEXPECTED_TOKEN` from 4 to 5
`a = -<U+0663>` | `UNEXPECTED_TOKEN` from 4 to 5

<a id="neg-7"></a>

### NEG-7: Keyword before a parenthesis

A keyword directly before `(` is a function name, so `NOT(a)` is a call of a
function named `NOT`, not a negation. With whitespace before the `(`, `NOT (a)`
is a negation.

Reason: The grammar allows a keyword as a function name, and `NOT` negates only
when whitespace follows it. The grammar also advises services against such
function names, so a checker rejects a call of `NOT` unless the service declares
one. The einride/aip-go parser reads `NOT(a)` as a negation, and LUCI reads it
as a sequence of the TEXT `NOT` and `a`.

Filter        | Result
------------- | -------------------------------------
`NOT(a)`      | A call of `NOT`
`NOT (a)`     | The negation of `a`
`NOT(a OR b)` | `UNEXPECTED_TOKEN` from 6 to 8
`a AND(b)`    | A sequence of `a` and a call of `AND`

<a id="members-calls"></a>

## Members and calls

These rules decide the form of members, function names, and argument lists.

<a id="member-1"></a>

### MEMBER-1: Members

A member is a value followed by zero or more fields, each after a `.`. A value
is a TEXT or a STRING, and a field is a TEXT, a STRING, or a keyword.

Reason: The grammar defines a member as a value and then fields after `DOT`, and
a field as a value or a keyword. The einride/aip-go parser agrees. LUCI rejects
`a.AND = 42`.

Filter                 | Result
---------------------- | ---------------------------------------------------
`a.b.c = "foo"`        | A restriction whose left side is the member `a.b.c`
`expr.type_map.1.type` | A member with three fields
`a.AND = 42`           | A restriction whose left side is the member `a.AND`

<a id="member-2"></a>

### MEMBER-2: Keywords are not values

A keyword cannot be a value, so a keyword cannot start a member or stand alone
as an argument.

Reason: In the grammar, a value is a TEXT or a STRING, and a keyword can be only
a field or part of a function name. The einride/aip-go parser agrees. LUCI reads
a keyword as a TEXT when no whitespace follows it, so it accepts `a = OR`.

Filter   | Result
-------- | ------------------------------
`AND`    | `UNEXPECTED_TOKEN` from 0 to 3
`a = OR` | `UNEXPECTED_TOKEN` from 4 to 6
`AND.a`  | `UNEXPECTED_TOKEN` from 0 to 3

<a id="call-1"></a>

### CALL-1: Calls

A call is a name directly followed by `(`. The name is one or more parts joined
by `.`, and each part is a TEXT or a keyword. With whitespace before the `(`,
the name is a TEXT, and the group is a term of its own.

Reason: The grammar defines a function as one or more names joined by `DOT` and
then an argument list in parentheses, and a name as a TEXT or a keyword, so a
STRING cannot be a name. The einride/aip-go parser agrees. LUCI does not support
calls, so it reads `experiment.rollout <= cohort(request.user)` as the
restriction `experiment.rollout <= cohort` followed by `request.user`.

Filter                 | Result
---------------------- | --------------------------------------------------------------
`cohort(request.user)` | A call of `cohort` whose argument is the member `request.user`
`math.mem('30mb')`     | A call of `math.mem` whose argument is the STRING `30mb`
`call (a)`             | Same as `call a`
`"call"(a)`            | `UNEXPECTED_TOKEN` from 0 to 6

<a id="call-2"></a>

### CALL-2: Argument lists

Commas separate the arguments of a call, and the list can be empty. A comma
needs an argument on both sides.

Reason: In the grammar, an argument list is one argument followed by more
arguments after `COMMA`, and a function can leave out the whole list. The
einride/aip-go parser accepts a trailing comma, as in `call(a,)`, and LUCI does
not support calls, so this rule makes a trailing comma an error, as principle 3
asks.

Filter                       | Result
---------------------------- | ------------------------------------
`call()`                     | A call of `call` with no arguments
`regex(m.key, '^.*prod.*$')` | A call of `regex` with two arguments
`call(a,)`                   | `UNEXPECTED_TOKEN` from 7 to 8
`call(,a)`                   | `UNEXPECTED_TOKEN` from 5 to 6
`call(a,,b)`                 | `UNEXPECTED_TOKEN` from 7 to 8

<a id="call-3"></a>

### CALL-3: Arguments of a call

An argument of a call is a member, a call, or a group, like the argument of a
restriction ([EXPR-8](#expr-8)). [NEG-6](#neg-6) applies to it too.

Reason: The grammar uses the same production for both kinds of argument. The
einride/aip-go parser agrees.

Filter            | Result
----------------- | ------------------------------------------------
`call(a AND b)`   | `UNEXPECTED_TOKEN` from 7 to 10
`call((a AND b))` | A call whose argument is an `AND` of `a` and `b`
`call(a = b)`     | `UNEXPECTED_TOKEN` from 7 to 8
`call(cohort(a))` | A call whose argument is a call of `cohort`

<a id="call-4"></a>

### CALL-4: Nothing after a call

A call has no fields and no second argument list: nothing follows its `)`
directly.

Reason: The grammar has no production that continues after the `)` of a
function. All three existing parsers reject `call(a).b`.

Filter       | Result
------------ | -----------------------------------------------
`call(a).b`  | `UNEXPECTED_TOKEN` from 7 to 8
`call(a)(b)` | `UNEXPECTED_TOKEN` from 7 to 8
`call(a) b`  | A sequence of a call of `call` and the TEXT `b`

<a id="values"></a>

## Values

These rules decide how the parser keeps operands that get their meaning from a
checker or an evaluator.

<a id="value-1"></a>

### VALUE-1: The has operator

`:` is a comparator like the others, and the tree keeps its argument as the
filter writes it, so a TEXT argument stays a TEXT.

Reason: AIP-160 gives `:` a meaning that depends on the type of the field on its
left, which is a matter for a checker and an evaluator. The einride/aip-go
parser turns a TEXT argument of `:` into a STRING, so its tree no longer shows
whether the argument had quotes. LUCI keeps the TEXT.

Filter     | Result
---------- | -------------------------------------------------------
`m:foo`    | A restriction with `:` whose argument is the TEXT `foo`
`m.foo:*`  | A restriction with `:` whose argument is the TEXT `*`
`r.foo:42` | A restriction with `:` whose argument is the TEXT `42`

<a id="value-2"></a>

### VALUE-2: Wildcards

`*` is an ordinary character in a TEXT and in a STRING, and the tree does not
mark it. No escape gives a `*` that differs from a wildcard: `"\u002A.foo"` and
`"*.foo"` are the same STRING, and `\*` is an error ([STRING-3](#string-3)).

Reason: AIP-160 gives `*` a meaning in comparisons, such as `a = "*.foo"` and
`m.foo:*`, and that meaning belongs to an evaluator. AIP-160 defines no way to
write a literal `*`, and this specification adds none. All three existing
parsers treat `*` as an ordinary character.

Filter             | Result
------------------ | -------------------------------------------------------------------
`a = "*.foo"`      | A restriction whose argument is the STRING `*.foo`
`a = "\u002A.foo"` | Same as `a = "*.foo"`
`a = *.foo`        | A restriction whose argument is the member `*` with the field `foo`

<a id="value-3"></a>

### VALUE-3: The `true`, `false`, and `null` identifiers

`true`, `false`, and `null` are TEXT.

Reason: AIP-160 says that these identifiers carry meaning only in the context of
a typed field, so a checker decides what they mean. All three existing parsers
read them as TEXT.

Filter     | Result
---------- | -----------------------------------------------
`a = true` | A restriction whose argument is the TEXT `true`
`a = null` | A restriction whose argument is the TEXT `null`

<a id="value-4"></a>

### VALUE-4: Timestamps

A timestamp with a time of day needs quotes, because it contains `:`, which is a
comparator. A date such as `2012-04-21` needs none ([TOKEN-4](#token-4)).

Reason: AIP-160 writes timestamps in the format of RFC 3339, such as
`2012-04-21T11:30:00-04:00`. Without quotes, the first `:` in it starts a second
comparator, so the filter is an error ([EXPR-7](#expr-7)). All three existing
parsers reject the timestamp without quotes.

Filter                            | Result
--------------------------------- | -----------------------------------------------------
`a = "2012-04-21T11:30:00-04:00"` | A restriction whose argument is a STRING
`a = 2012-04-21T11:30:00-04:00`   | `UNEXPECTED_TOKEN` from 17 to 18
`a < 2012-04-21`                  | A restriction whose argument is the TEXT `2012-04-21`

<a id="limits"></a>

## Limits

A parser has two limits. Each limit has a default, and an option of the parser
sets it to any positive integer. A conformance test can set the options, so
that a short filter reaches a limit. There is no limit on the number
of nodes in a tree: every node below the root needs at least one character of
its own, so the length limit also bounds the number of nodes.

<a id="limit-1"></a>

### LIMIT-1: Length

A filter that is longer than the length limit is an error. The length counts
characters, and the default limit is 100,000. For input that [CHAR-1](#char-1)
rejects, the length also counts each byte outside a valid UTF-8 sequence and
each lone surrogate as one character.

Reason: AIP-160 sets no limit, and none of the three existing parsers has one.
The parser of [cel-go] has the same default for the expressions of the _Common
Expression Language_ (_CEL_). The length is the first check
([ERROR-2](#error-2)), so it also needs a count for input that
[CHAR-1](#char-1) rejects. Go and JavaScript count such a byte or surrogate as
one character when they iterate over a string.

Filter            | Result
----------------- | -----------------------------------------
`a` 100,000 times | One TEXT
`a` 100,001 times | `FILTER_TOO_LONG` from 100,000 to 100,001

[cel-go]: https://github.com/cel-expr/cel-go

<a id="limit-2"></a>

### LIMIT-2: Nesting depth

Parentheses that nest deeper than the depth limit are an error. The depth of a
`(` is the number of parentheses that are open after it, counting itself, and
the parentheses of groups and of calls both count. The default limit is 250.

Reason: A parser that descends recursively needs stack space for each level.
Both existing Go parsers end the process on 1,000,000 nested parentheses, which
is a filter of 2 MB, and a caller cannot recover from that error. LUCI
TypeScript fails at a depth between 2,000 and 5,000. The parser of cel-go has
the same default of 250.

Filter                            | Result
--------------------------------- | --------------------------------------
`a` in 250 nested groups          | Same as `a`
`a` in 251 nested groups          | `NESTING_TOO_DEEP` from 250 to 251
`a` in 250 nested calls of `call` | 250 nested calls of `call`
`a` in 251 nested calls of `call` | `NESTING_TOO_DEEP` from 1,254 to 1,255

<a id="trees"></a>

## Trees

These rules decide the tree of a valid filter and how the conformance tests
write it.

<a id="tree-1"></a>

### TREE-1: Nodes

The tree of a valid filter has a root, which holds the node of the expression,
or no node for the empty filter. Each node has one of these kinds:

Kind          | Production    | Content
------------- | ------------- | -------------------------------------------------
`and`         | `expression`  | Two or more operands joined by `AND`
`sequence`    | `sequence`    | Two or more operands with whitespace between them
`or`          | `factor`      | Two or more operands joined by `OR`
`not`         | `term`        | One operand and its operator, `NOT` or `-`
`restriction` | `restriction` | A comparable, a comparator, and an argument
`member`      | `member`      | A value and one or more fields
`call`        | `function`    | A function name and zero or more arguments
`text`        | `value`       | A TEXT
`string`      | `value`       | A STRING

Reason: Each kind stands for a production of the grammar, so that a node leads
back to the text of AIP-160. A sequence has a kind of its own, because the
grammar lets a service with fuzzy matching rank the results of a sequence by the
number of factors that match, and it makes a sequence equivalent to `AND` only
under exact matching.

Filter             | Result
------------------ | --------------------------------------------------------------------
`a b AND c`        | An `and` node whose operands are a `sequence` node and a `text` node
`-file:".java"`    | A `not` node whose operand is a `restriction` node
`math.mem('30mb')` | A `call` node with the name `math.mem` and one `string` node

<a id="tree-2"></a>

### TREE-2: One operand makes no node

A production with only one operand makes no node of its own. The filter `a` is a
`text` node, without an `and`, `sequence`, `or`, `restriction`, or `member` node
around it. So a `member` node has at least one field, and a `restriction` node
has a comparator.

Reason: A node for a production with one operand would add no information, and
every tree would be several levels deeper. Without such nodes, each node stands
for an operator, a member, a call, or a value of the filter.

Filter  | Result
------- | ------------------------------------------
`a`     | A `text` node and no other node
`a.b`   | A `member` node with one field
`a = b` | A `restriction` node with two `text` nodes

<a id="tree-3"></a>

### TREE-3: Groups

Parentheses make no node: the node of the expression inside a group takes the
place of the group, so `(a)` has the same tree as `a`. An operation inside a
group stays a node of its own, also when its parent has the same kind:
`(a AND b) AND c` is an `and` node whose first operand is the `and` node of
`a AND b`.

Reason: The nodes already show the structure that the parentheses set. A group
still counts as one operand, as it does in the grammar: there, `(a b) c` is a
sequence of two factors, the group and `c`, and a service that ranks a sequence
by its factors counts two. For `AND` and `OR`, a consumer that wants one node
for `(a AND b) AND c` can merge the operands.

Filter            | Result
----------------- | ----------------------------------------------------------------------------
`(a)`             | Same as `a`
`((a AND b))`     | Same as `a AND b`
`(a AND b) AND c` | An `and` node with two operands, the first of which is an `and` node
`a AND b AND c`   | An `and` node with three operands
`(a b) c`         | A `sequence` node with two operands, the first of which is a `sequence` node

<a id="tree-4"></a>

### TREE-4: Positions

Every node except the root has a start and an end. Both count characters from
the start of the filter, and the end is the position after the last character of
the node. A node covers its first token, its last token, and everything between
them. The parentheses of a group among its operands are inside the node, and the
parentheses of a group around the node are outside it.

Reason: With positions, a checker can point at the part of a filter that it
rejects, such as an unknown field. Characters give the same numbers in every
programming language. A library can report positions in the unit that its
language uses to index strings, and a conformance runner converts them.

Filter         | Result
-------------- | --------------------------------------------------------------------------
`a = "foo"`    | A `restriction` node from 0 to 9, whose `string` node is from 4 to 9
`NOT (a OR b)` | A `not` node from 0 to 12, whose `or` node is from 5 to 11
`(a) b`        | A `sequence` node from 0 to 5, whose first `text` node is from 1 to 2
`a = -30`      | A `restriction` node whose argument, the `text` node `-30`, is from 4 to 7

<a id="tree-5"></a>

### TREE-5: JSON encoding

The conformance tests write a tree as a JSON object. The root is an object with
the property `kind` set to `filter`, and with the property `expression` set to
the node of the expression unless the filter is empty. A node is an object with
the properties `kind`, `start`, and `end`, and the properties of its kind:

Kind                    | Property     | Value
----------------------- | ------------ | -------------------------------------------------------------------
`and`, `sequence`, `or` | `operands`   | An array of two or more nodes
`not`                   | `operator`   | `NOT` or `-`
`not`                   | `operand`    | A node
`restriction`           | `comparable` | A `text`, `string`, `member`, or `call` node
`restriction`           | `comparator` | The comparator, such as `<=`
`restriction`           | `argument`   | A node
`member`                | `value`      | A `text` or `string` node
`member`                | `fields`     | An array of one or more `text` or `string` nodes
`call`                  | `name`       | The function name, with its parts joined by `.`, such as `math.mem`
`call`                  | `arguments`  | An array of zero or more nodes
`text`                  | `value`      | The characters of the TEXT
`string`                | `value`      | The value of the STRING, with each escape replaced by its character

A keyword that is a field is a `text` node, and a keyword in a function name is
a part of the name. A TEXT is never a keyword ([TOKEN-6](#token-6)), so neither
encoding is ambiguous. The filter `-file:".java"` has this tree:

```json
{
  "kind": "filter",
  "expression": {
    "kind": "not",
    "start": 0,
    "end": 13,
    "operator": "-",
    "operand": {
      "kind": "restriction",
      "start": 1,
      "end": 13,
      "comparable": {"kind": "text", "start": 1, "end": 5, "value": "file"},
      "comparator": ":",
      "argument": {"kind": "string", "start": 6, "end": 13, "value": ".java"}
    }
  }
}
```

Reason: JSON needs no extra parser in most programming languages, and the
conformance tests already use it. The property names follow the
[Google JSON Style Guide].

[Google JSON Style Guide]: https://google.github.io/styleguide/jsoncguide.html

<a id="errors"></a>

## Errors

These rules decide the error of an invalid filter: its code and its span.

<a id="error-1"></a>

### ERROR-1: Error codes

An invalid filter has one error, which has a code and a span. The span has a
start and an end, which count characters as the positions of a node do
([TREE-4](#tree-4)). These are the codes:

Code                  | Error                                                                                                                                                          | Span
--------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- | -----------------------------------------------------------------------------------------------------
`FILTER_TOO_LONG`     | The filter is longer than the length limit ([LIMIT-1](#limit-1)).                                                                                              | From the length limit to the end of the filter
`INVALID_ENCODING`    | The input is not a sequence of Unicode scalar values ([CHAR-1](#char-1)).                                                                                      | The first byte or code unit that is not part of one
`INVALID_CHARACTER`   | A character that cannot appear at its place ([CHAR-3](#char-3), [CHAR-4](#char-4), [STRING-4](#string-4)), or a `!` that no `=` follows ([TOKEN-1](#token-1)). | The character
`UNTERMINATED_STRING` | A STRING without its closing quote ([STRING-5](#string-5)).                                                                                                    | From the opening quote to the end of the filter
`INVALID_ESCAPE`      | An escape that [STRING-2](#string-2) does not list ([STRING-3](#string-3)).                                                                                    | The backslash, the character after it, and for `\u`, the hexadecimal digits that follow, at most four
`UNEXPECTED_TOKEN`    | A token that the grammar does not allow at its place ([ERROR-3](#error-3)).                                                                                    | The token
`UNEXPECTED_END`      | The filter ends where the grammar needs more ([ERROR-3](#error-3)).                                                                                            | The empty span at the end of the filter
`NESTING_TOO_DEEP`    | A `(` that nests deeper than the depth limit ([LIMIT-2](#limit-2)).                                                                                            | The `(`

Reason: A program needs a stable code to tell errors apart, and the span shows a
person the characters to fix, such as a whole unterminated STRING. A library
also gives a message, but its wording can differ between libraries and releases,
so the conformance tests compare only the code and the span. A few broad codes
are easier to keep the same in two libraries than a code for each rule, and the
span and the message carry the detail. The span of a `(` that nests too deep is
the `(` alone, because a parser stops before the end of its group.

Filter       | Result
------------ | ---------------------------------
`a = "foo`   | `UNTERMINATED_STRING` from 4 to 8
`a = "\x41"` | `INVALID_ESCAPE` from 5 to 7
`(a`         | `UNEXPECTED_END` from 2 to 2
`a)`         | `UNEXPECTED_TOKEN` from 1 to 2

<a id="error-2"></a>

### ERROR-2: The first error

A parser checks a filter in three steps and reports the first error that it
finds:

1.  The length ([LIMIT-1](#limit-1)).
2.  The characters and the tokens, from left to right. This step finds
    `INVALID_ENCODING`, `INVALID_CHARACTER`, `UNTERMINATED_STRING`, and
    `INVALID_ESCAPE`.
3.  The grammar, from left to right. This step finds `UNEXPECTED_TOKEN`,
    `UNEXPECTED_END`, and `NESTING_TOO_DEEP`.

An error in a token therefore comes before an error in the grammar, also when
the error in the grammar is earlier in the filter. Inside a STRING, the first
character that breaks a rule is the error, so an invalid escape or character
comes before a missing closing quote. When the filter ends in the middle of an
escape, the error is `UNTERMINATED_STRING`.

One character can break an escape and another rule at once: the character
directly after a backslash, or the character where a `\u` escape needs a digit.
A byte or a code unit that [CHAR-1](#char-1) rejects is then the error itself,
with the code `INVALID_ENCODING`. A control character, which
[STRING-4](#string-4) rejects, makes the escape the error, with the code
`INVALID_ESCAPE`.

A `(` that the grammar does not allow at its place is an `UNEXPECTED_TOKEN`,
also when it nests deeper than the depth limit ([LIMIT-2](#limit-2)).

Reason: With a fixed order, every library reports the same error for a filter
with several errors, however far its parser reads ahead. Each step needs only
the result of the step before it, so a parser can split the whole filter into
tokens before it parses them. The length comes first, so that a parser stops at
a long filter before it splits it into tokens. A parser decodes a character
before it checks what the character is, so it finds a byte or a code unit that
CHAR-1 rejects before it finds a broken escape. A control character breaks an
escape like any other character that does not fit, and the escape starts before
it. A parser counts a `(` toward the depth when it opens a group or an argument
list, which it does only where the grammar allows one.

Filter                            | Result
--------------------------------- | ---------------------------------
`a) "foo`                         | `UNTERMINATED_STRING` from 3 to 7
`a = "\x`                         | `INVALID_ESCAPE` from 5 to 7
`a = "\u00`                       | `UNTERMINATED_STRING` from 4 to 9
`a = "\u00"`                      | `INVALID_ESCAPE` from 5 to 9
`a = "\<TAB>"`                    | `INVALID_ESCAPE` from 5 to 7
The bytes `22 5C FF 22` in Go     | `INVALID_ENCODING` from 2 to 3
`"\u00<U+D800>"` in TypeScript    | `INVALID_ENCODING` from 5 to 6
`(a.(b))` with a depth limit of 1 | `UNEXPECTED_TOKEN` from 3 to 4

<a id="error-3"></a>

### ERROR-3: Errors in the grammar

An error in the grammar is the first token that the grammar does not allow at
its place, and the span of the error is that token. Whitespace is a token too,
so the error of `- a` is the whitespace. When that token is the end of the
filter, the code is `UNEXPECTED_END`, and otherwise it is `UNEXPECTED_TOKEN`.

In two places, a parser reads ahead before it decides, and these rules choose
the token there:

*   A parser reads values and keywords joined by `.` as a whole. When `(`
    follows them directly, they are a function name, and a STRING among them is
    the error. Otherwise, they are a member or a value, and a keyword at their
    start is the error.
*   In an argument, a `-` that no digit follows directly is the error
    ([NEG-6](#neg-6)).

Reason: A parser that checks each token as it reads it stops at the first token
that the grammar does not allow, so most errors need no rule of their own.
Without the two rules, the error of `a = OR` would be at the end of the filter,
because `a = OR(b)` is valid, and the error of `a = -b` would be at `b`, because
`a = -3` is valid. The keyword and the `-` are the more useful places to show.

Filter      | Result
----------- | ------------------------------
`a.`        | `UNEXPECTED_END` from 2 to 2
`a AND<SP>` | `UNEXPECTED_END` from 6 to 6
`- a`       | `UNEXPECTED_TOKEN` from 1 to 2
`a = OR`    | `UNEXPECTED_TOKEN` from 4 to 6
`a."b"(c)`  | `UNEXPECTED_TOKEN` from 2 to 5
`call(-a)`  | `UNEXPECTED_TOKEN` from 5 to 6

<a id="canonical-form"></a>

## Canonical form

These rules decide the canonical form of a valid filter: the filter that a
printer writes for its tree.

<a id="canon-1"></a>

### CANON-1: Canonical form

The canonical form of a valid filter is the filter that the rules CANON-1 to
CANON-4 write for its tree. The tree of the canonical form has the same nodes as
the tree of the filter, possibly at other positions, so two filters have the
same canonical form when, and only when, their trees have the same nodes. A
negation keeps its operator, because the tree records it ([NEG-5](#neg-5)), and
the canonical form of the empty filter is the empty string.

The canonical form can be longer than the filter, as `package=com.google`
becomes `package = com.google`. A parse of the canonical form with the length
limit of the filter can then fail ([LIMIT-1](#limit-1)).

Reason: A program that builds a tree, such as a filter editor, needs the filter
of the tree to send in a request. With one canonical form, the libraries of this
repository write the same filter for the same tree, and a service can find out
whether two filters have the same tree by comparing their canonical forms.
AIP-160 defines no canonical form.

Filter                                     | Canonical form
------------------------------------------ | ----------------------------------------
The empty filter                           | The empty string
`NOT 30`                                   | `NOT 30`
`-30`                                      | `-30`
`(msg.endsWith('world') AND retries < 10)` | `msg.endsWith("world") AND retries < 10`

<a id="canon-2"></a>

### CANON-2: Whitespace

Outside each STRING, the canonical form has one space at each of these places
and no other whitespace:

*   On both sides of `AND` and `OR`
*   Between the parts of a sequence
*   After `NOT`
*   On both sides of each comparator except `:`
*   After each comma between the arguments of a call

Reason: The grammar needs whitespace around `AND` and `OR`, between the parts of
a sequence, and after `NOT` ([EXPR-2](#expr-2), [EXPR-3](#expr-3),
[NEG-1](#neg-1)), and one space is enough. Most examples of the grammar put a
space on both sides of a comparator, as in `msg != 'hello'`, but none around
`:`, as in `map:key`, and they put a space after a comma, as in
`regex(m.key, '^.*prod.*$')`. The printer of LUCI TypeScript also writes one
space on both sides of `AND`, `OR`, and each comparator except `:`.

Filter                                       | Canonical form
-------------------------------------------- | --------------------------------------------
`package=com.google`                         | `package = com.google`
`map : key`                                  | `map:key`
`experiment.rollout<=cohort( request.user )` | `experiment.rollout <= cohort(request.user)`
`regex(m.key,'^.*prod.*$')`                  | `regex(m.key, "^.*prod.*$")`
`<SP>New<TAB>York<SP><SP>Giants<LF>`         | `New York Giants`

<a id="canon-3"></a>

### CANON-3: Groups

The canonical form has a group around a node exactly when this table lists the
kind of the node for its place:

Place                                         | Kinds with a group
--------------------------------------------- | ---------------------------------------------
An operand of an `and` node                   | `and`
An operand of a `sequence` node               | `and`, `sequence`
An operand of an `or` node                    | `and`, `sequence`, `or`
The operand of a `not` node                   | `and`, `sequence`, `or`, `not`
An argument of a `restriction` or `call` node | `and`, `sequence`, `or`, `not`, `restriction`

Reason: Parentheses make no node ([TREE-3](#tree-3)), so the tree does not show
where a filter has groups. The grammar allows a node of a listed kind at its
place only inside a group, so every filter with the tree has these groups, and
the canonical form has no others. It therefore nests no deeper than the filter,
and the depth limit that accepts a filter accepts its canonical form
([LIMIT-2](#limit-2)). The grammar writes its examples `a b AND c AND d` and
`New York Giants OR Yankees` without groups, and it calls `(a b) AND c AND d`
and `New York (Giants OR Yankees)` equivalent to them. The printer of LUCI
TypeScript keeps the groups of the filter, because its tree keeps them.

Filter                         | Canonical form
------------------------------ | ----------------------------
`New York (Giants OR Yankees)` | `New York Giants OR Yankees`
`((a AND b))`                  | `a AND b`
`(a AND b) AND c`              | `(a AND b) AND c`
`NOT (a OR b)`                 | `NOT (a OR b)`
`a = (-30)`                    | `a = (-30)`

<a id="canon-4"></a>

### CANON-4: Quotes and escapes

A STRING in the canonical form has double quotes, and these characters of its
value appear as escapes:

Character                                                                  | Escape
-------------------------------------------------------------------------- | -------------------------------------------------------------------------
Double quote                                                               | `\"`
Backslash                                                                  | `\\`
Backspace, `U+0008`                                                        | `\b`
Form feed, `U+000C`                                                        | `\f`
Line feed, `U+000A`                                                        | `\n`
Carriage return, `U+000D`                                                  | `\r`
Tab, `U+0009`                                                              | `\t`
Any other character from `U+0000` to `U+001F` or from `U+007F` to `U+009F` | `\u` and four lowercase hexadecimal digits, such as `\u001b` for `U+001B`

Every other character of the value appears raw, such as `'` and `U+00A0`.

Reason: These are the quotes and escapes that `JSON.stringify` writes, and the
printer of LUCI TypeScript writes each STRING with that function. JSON leaves
`U+007F` to `U+009F` raw, but [STRING-4](#string-4) does not allow them raw, so
the canonical form escapes them too. Both kinds of STRING accept each of these
escapes ([STRING-2](#string-2)).

Filter           | Canonical form
---------------- | ----------------
`msg != 'hello'` | `msg != "hello"`
`a = 'a"b'`      | `a = "a\"b"`
`a = 'a\'b'`     | `a = "a'b"`
`a = "\u00E9"`   | `a = "é"`
`a = "a\u0009b"` | `a = "a\tb"`
`a = "\u001B"`   | `a = "\u001b"`

<a id="grammar"></a>

## AIP-160 grammar

AIP-160 defines its syntax in the [`ebnf-filtering.txt`][EBNF grammar] file, and
the rules of this document refer to its productions. This section reproduces the
file without changes.

```text
# Filter, possibly empty
filter
    : [expression]
    ;


# Expressions may either be a conjunction (AND) of sequences or a simple
# sequence.
#
# Note, the AND is case-sensitive.
#
# Example: `a b AND c AND d`
#
# The expression `(a b) AND c AND d` is equivalent to the example.
expression
    : sequence {WS AND WS sequence}
    ;

# Sequence is composed of one or more whitespace (WS) separated factors.
#
# A sequence expresses a logical relationship between 'factors' where
# the ranking of a filter result may be scored according to the number
# factors that match and other such criteria as the proximity of factors
# to each other within a document.
#
# When filters are used with exact match semantics rather than fuzzy
# match semantics, a sequence is equivalent to AND.
#
# Example: `New York Giants OR Yankees`
#
# The expression `New York (Giants OR Yankees)` is equivalent to the
# example.
sequence
    : factor {WS factor}
    ;


# Factors may either be a disjunction (OR) of terms or a simple term.
#
# Note, the OR is case-sensitive.
#
# Example: `a < 10 OR a >= 100`
factor
    : term {WS OR WS term}
    ;

# Terms may either be unary or simple expressions.
#
# Unary expressions negate the simple expression, either mathematically `-`
# or logically `NOT`. The negation styles may be used interchangeably.
#
# Note, the `NOT` is case-sensitive and must be followed by at least one
# whitespace (WS).
#
# Examples:
# * logical not     : `NOT (a OR b)`
# * alternative not : `-file:".java"`
# * negation        : `-30`
term
    : [(NOT WS | MINUS)] simple
    ;

# Simple expressions may either be a restriction or a nested (composite)
# expression.
simple
    : restriction
    | composite
    ;

# Restrictions express a relationship between a comparable value and a
# single argument. When the restriction only specifies a comparable
# without an operator, this is a global restriction.
#
# Note, restrictions are not whitespace sensitive.
#
# Examples:
# * equality         : `package=com.google`
# * inequality       : `msg != 'hello'`
# * greater than     : `1 > 0`
# * greater or equal : `2.5 >= 2.4`
# * less than        : `yesterday < request.time`
# * less or equal    : `experiment.rollout <= cohort(request.user)`
# * has              : `map:key`
# * global           : `prod`
#
# In addition to the global, equality, and ordering operators, filters
# also support the has (`:`) operator. The has operator is unique in
# that it can test for presence or value based on the proto3 type of
# the `comparable` value. The has operator is useful for validating the
# structure and contents of complex values.
restriction
    : comparable [comparator arg]
    ;

# Comparable may either be a member or function.
comparable
    : member
    | function
    ;

# Member expressions are either value or DOT qualified field references.
#
# Example: `expr.type_map.1.type`
member
    : value {DOT field}
    ;

# Function calls may use simple or qualified names with zero or more
# arguments.
#
# All functions declared within the list filter, apart from the special
# `arguments` function must be provided by the host service.
#
# Examples:
# * `regex(m.key, '^.*prod.*$')`
# * `math.mem('30mb')`
#
# Antipattern: simple and qualified function names may include keywords:
# NOT, AND, OR. It is not recommended that any of these names be used
# within functions exposed by a service that supports list filters.
function
    : name {DOT name} LPAREN [argList] RPAREN
    ;

# Comparators supported by list filters.
comparator
    : LESS_EQUALS      # <=
    | LESS_THAN        # <
    | GREATER_EQUALS   # >=
    | GREATER_THAN     # >
    | NOT_EQUALS       # !=
    | EQUALS           # =
    | HAS              # :
    ;

# Composite is a parenthesized expression, commonly used to group
# terms or clarify operator precedence.
#
# Example: `(msg.endsWith('world') AND retries < 10)`
composite
    : LPAREN expression RPAREN
    ;

# Value may either be a TEXT or STRING.
#
# TEXT is a free-form set of characters without whitespace (WS)
# or . (DOT) within it. The text may represent a variable, string,
# number, boolean, or alternative literal value and must be handled
# in a manner consistent with the service's intention.
#
# STRING is a quoted string which may or may not contain a special
# wildcard `*` character at the beginning or end of the string to
# indicate a prefix or suffix-based search within a restriction.
value
    : TEXT
    | STRING
    ;

# Fields may be either a value or a keyword.
field
    : value
    | keyword
    ;

# Names may either be TEXT or a keyword.
name
    : TEXT
    | keyword
    ;

argList
    : arg { COMMA arg}
    ;

arg
    : comparable
    | composite
    ;

keyword
    : NOT
    | AND
    | OR
    ;
```

<a id="see-also"></a>

## See also

*   [AIP-160]: the filtering language that this document specifies further
*   [Conformance tests](../conformance/README.md): the test data that checks
    these rules
*   [einride/aip-go] and [LUCI]: the existing parsers that the reasons compare
    with
*   [cel-go]: the source of the default limits

<a id="attribution"></a>

## Attribution

Portions of this page are reproduced from work created and shared by Google and
used according to terms described in the
[Creative Commons 4.0 Attribution License][CC BY 4.0]. The section
[AIP-160 grammar](#grammar) reproduces the [EBNF grammar] of [AIP-160].

[CC BY 4.0]: https://creativecommons.org/licenses/by/4.0/
