package ask

import _ "embed"

//go:embed schema.md
var schemaDoc string

//go:embed example.json
var exampleForm []byte

// Example ist ein gültiger Beispiel-Fragebogen mit allen Arten.
func Example() []byte { return exampleForm }

// SchemaText beschreibt leno.ask/1 und leno.ask.answers/1 für Agenten,
// mit dem Beispiel-Fragebogen am Ende.
func SchemaText() string { return schemaDoc + "```json\n" + string(exampleForm) + "```\n" }
