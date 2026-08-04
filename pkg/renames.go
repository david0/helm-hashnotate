package pkg

// Renames tracks ConfigMap and Secret name mappings after hash-suffixing.
// Keys are "namespace/oldName", values are the new hashed name.
type Renames struct {
	configMaps map[string]string
	secrets    map[string]string
}

func NewRenames() *Renames {
	return &Renames{
		configMaps: make(map[string]string),
		secrets:    make(map[string]string),
	}
}

func (r *Renames) AddConfigMap(namespace, oldName, newName string) {
	r.configMaps[namespace+"/"+oldName] = newName
}

func (r *Renames) AddSecret(namespace, oldName, newName string) {
	r.secrets[namespace+"/"+oldName] = newName
}

func (r *Renames) ResolveConfigMap(namespace, name string) string {
	if newName, ok := r.configMaps[namespace+"/"+name]; ok {
		return newName
	}
	if newName, ok := r.configMaps["/"+name]; ok {
		return newName
	}
	return name
}

func (r *Renames) ResolveSecret(namespace, name string) string {
	if newName, ok := r.secrets[namespace+"/"+name]; ok {
		return newName
	}
	if newName, ok := r.secrets["/"+name]; ok {
		return newName
	}
	return name
}
