package adventure

import (
	"fmt"
	"log"
	"maps"
	"regexp"
	"strings"

	"fsm-quest/pkg/fsm"

	"github.com/expr-lang/expr"
)

// placeholder is a regular expression used to identify placeholders in the text that need to be interpolated.
// E.g. "Hello, {name}!" or "The monster is {monster_health <= 0 ? 'dead' : 'alive'}"
var placeholder = regexp.MustCompile(`\{([^{}]+)\}`)

// Keep failed placeholders visible so the author can find them in the narrative.
func interpolate(text string, machine *fsm.FSM, letResults map[string]any, stringStore *StringStore) string {
	if !placeholder.MatchString(text) {
		return text
	}

	// TODO: Factor this out somehow, maybe into a helper that builds the environment map for interpolation
	env := make(map[string]any, len(stringStore.memoryKeys)+len(letResults))

	maps.Copy(env, letResults)
	for _, key := range stringStore.memoryKeys {
		v, ok := machine.Get(key)
		if !ok {
			continue
		}

		switch v.Kind {
		case fsm.IntKind:
			env[key] = v.Int
		case fsm.StringKind:
			env[key] = v.String
		}
	}

	return placeholder.ReplaceAllStringFunc(text, func(match string) string {
		exp := match[1 : len(match)-1]
		program, err := expr.Compile(exp, expr.Env(env), expr.DisableBuiltin("now"))
		if err != nil {
			log.Printf("compile narrative expression %q: %v", exp, err)
			return match
		}
		result, err := expr.Run(program, env)
		if err != nil {
			log.Printf("evaluate narrative expression %q: %v", exp, err)
			return match
		}
		return fmt.Sprint(result)
	})
}

func replaceInPlaceholders(text, old, prefix string) string {
	return placeholder.ReplaceAllStringFunc(text, func(match string) string {
		return strings.ReplaceAll(match, old, prefix)
	})
}
