package version

var (
	Version = "dev"
	Commit  = ""
	Date    = ""
)

type Info struct {
	Name    string `json:"name" yaml:"name"`
	Version string `json:"version" yaml:"version"`
	Commit  string `json:"commit,omitempty" yaml:"commit,omitempty"`
	Date    string `json:"date,omitempty" yaml:"date,omitempty"`
}

func Get() Info {
	return Info{
		Name:    "obs",
		Version: Version,
		Commit:  Commit,
		Date:    Date,
	}
}
