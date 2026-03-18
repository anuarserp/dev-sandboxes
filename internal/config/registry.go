package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type ContainerEntry struct {
	Name        string    `json:"name"`
	ContainerID string    `json:"container_id"`
	VolumeName  string    `json:"volume_name"`
	Repos       []string  `json:"repos"`
	CreatedAt   time.Time `json:"created_at"`
}

type Registry struct {
	Containers []ContainerEntry `json:"containers"`
}

func registryPath() (string, error) {
	base, err := BaseDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "containers.json"), nil
}

// Load reads the registry from disk.
func Load() (*Registry, error) {
	path, err := registryPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Registry{}, nil
		}
		return nil, err
	}

	var reg Registry
	if err := json.Unmarshal(data, &reg); err != nil {
		return nil, fmt.Errorf("corrupt registry: %w", err)
	}
	return &reg, nil
}

// Save writes the registry to disk.
func (r *Registry) Save() error {
	path, err := registryPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Find returns a container entry by name.
func (r *Registry) Find(name string) (*ContainerEntry, error) {
	for i := range r.Containers {
		if r.Containers[i].Name == name {
			return &r.Containers[i], nil
		}
	}
	return nil, fmt.Errorf("container %q not found", name)
}

// Add registers a new container.
func (r *Registry) Add(entry ContainerEntry) error {
	for _, c := range r.Containers {
		if c.Name == entry.Name {
			return fmt.Errorf("container %q already exists", entry.Name)
		}
	}
	r.Containers = append(r.Containers, entry)
	return r.Save()
}

// Remove deletes a container entry by name.
func (r *Registry) Remove(name string) error {
	for i, c := range r.Containers {
		if c.Name == name {
			r.Containers = append(r.Containers[:i], r.Containers[i+1:]...)
			return r.Save()
		}
	}
	return fmt.Errorf("container %q not found", name)
}
