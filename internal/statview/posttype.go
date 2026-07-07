package statview

// PostType mirrors the satellite package's PostType enum
// (satellite/src/Enums/PostType.php). The string values are sent to the API
// as-is, and each type has a default emoji icon.
type PostType string

const (
	PostTypeDefault PostType = "default"
	PostTypeInfo    PostType = "info"
	PostTypeDanger  PostType = "danger"
	PostTypeWarning PostType = "warning"
	PostTypeSuccess PostType = "success"
)

// icons maps each PostType to its default emoji, mirroring getIcon() in the
// satellite enum.
var icons = map[PostType]string{
	PostTypeDefault: "📣",
	PostTypeInfo:    "💁‍♂️",
	PostTypeDanger:  "🚨",
	PostTypeWarning: "⚠️",
	PostTypeSuccess: "✅",
}

// ParsePostType validates a raw string and returns the matching PostType.
// It returns false if the value is not a known type.
func ParsePostType(raw string) (PostType, bool) {
	t := PostType(raw)
	if _, ok := icons[t]; ok {
		return t, true
	}
	return "", false
}

// Icon returns the default emoji for the post type.
func (t PostType) Icon() string {
	return icons[t]
}

// AllTypes returns the valid post type values, for help text and validation
// messages.
func AllTypes() []string {
	return []string{
		string(PostTypeDefault),
		string(PostTypeInfo),
		string(PostTypeDanger),
		string(PostTypeWarning),
		string(PostTypeSuccess),
	}
}
