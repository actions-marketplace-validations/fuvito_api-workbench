package domain

const CurrentSchemaVersion = "1"

// Environment holds named variables that are substituted into requests at runtime.
// Switching environments changes variable values without modifying request definitions.
type Environment struct {
	SchemaVersion string
	Name          string
	Variables     []EnvironmentVariable
	Extensions    Extensions
	// AllowedProcessVars exists only during a run and is never saved. Nil lets ${NAME} read any process
	// variable, which is right when a person starts the run; otherwise only the names in it (clrsig mcp).
	AllowedProcessVars map[string]bool `json:"-" yaml:"-"`
}

type EnvironmentVariable struct {
	Name       string
	Value      string
	Secret     bool // redacted in UI, logs, and reports; value should reference an env var in CI/CD
	Extensions Extensions
	// Expanded and Unset exist only during a run and are never saved. Expanded says that the ${NAME}
	// references in Value have been dealt with, so that the value is not expanded a second time;
	// Unset lists the references whose process variable was not set.
	Expanded bool
	Unset    []EnvRef
	// Literal says that Value came from a server (a --setup extraction). It is used as it is: neither
	// ${NAME} nor {{name}} in it is read, or a server could ask for any value of the process or the
	// environment and be sent it.
	Literal bool
}

// EnvRef is a process environment variable that a value refers to but the process does not set.
type EnvRef struct {
	Name string // the process environment variable, for example API_TOKEN
	Var  string // the variable that refers to it, for example token
	// NotAllowed says the run may not read it (whether it is set is then not looked at).
	NotAllowed bool
}

func NewEnvironment(name string) *Environment {
	return &Environment{
		SchemaVersion: CurrentSchemaVersion,
		Name:          name,
	}
}

// SecretPlaceholder is what bundle export writes in place of a secret value.
const SecretPlaceholder = "CHANGE_ME"

// IsPlaceholder reports a secret that still holds SecretPlaceholder. It stands for a value that was
// left out, so everything that fills in values treats the variable as not there: sending the text
// as the secret would be wrong.
func (v EnvironmentVariable) IsPlaceholder() bool {
	return v.Secret && v.Value == SecretPlaceholder
}

// Lookup returns the value for the given variable name and whether it was found.
func (e *Environment) Lookup(name string) (string, bool) {
	for _, v := range e.Variables {
		if v.Name == name {
			return v.Value, true
		}
	}
	return "", false
}
