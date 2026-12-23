package image

type Repository struct {
	Registry string
	Path     string
}

func (r Repository) String() string {
	return r.Registry + "/" + r.Path
}

func (r Repository) WithTag(tag string) Reference {
	return Reference{Repository: r, Tag: tag}
}

type Reference struct {
	Repository Repository
	Tag        string
}

func (r Reference) String() string {
	return (TaggedName{Name: r.Repository.String(), Tag: r.Tag}).String()
}

// TaggedName joins an already formatted image name and its tag at external boundaries.
type TaggedName struct {
	Name string
	Tag  string
}

func (r TaggedName) String() string {
	return r.Name + ":" + r.Tag
}
