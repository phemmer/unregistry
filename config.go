package unregistry

// RegistryPrefixFromHost is the sentinel value for Config.RegistryPrefix that instructs the registry to derive the
// prefix from the HTTP Host header of each incoming request.
const RegistryPrefixFromHost = "*"

// Config represents the registry configuration.
type Config struct {
	// Addr is the address on which the registry server will listen.
	Addr string
	// ContainerdSock is the path to the containerd.sock socket.
	ContainerdSock string
	// ContainerdNamespace is the containerd namespace to use for storing images.
	ContainerdNamespace string
	// LogLevel is one of "debug", "info", "warn", "error".
	LogLevel string
	// LogFormatter to use for the logs. Either "text" or "json".
	LogFormatter string
	// RegistryPrefix, when non-empty, is prepended to the repository name when storing images in containerd.
	// This causes images to be stored as "<prefix>/<repo>:<tag>" instead of the default normalized form.
	// Use RegistryPrefixFromHost to derive the prefix from the HTTP Host header of each request.
	RegistryPrefix string
}
