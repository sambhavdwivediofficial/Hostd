module github.com/sambhavdwivediofficial/hostd/agent

go 1.23

require (
	github.com/docker/docker v27.3.1+incompatible
	github.com/docker/go-connections v0.5.0
	github.com/sambhavdwivediofficial/hostd/shared v0.0.0-00010101000000-000000000000
	github.com/shirou/gopsutil/v3 v3.24.5
	google.golang.org/grpc v1.67.1
	google.golang.org/protobuf v1.35.1
	gopkg.in/yaml.v3 v3.0.1
)

replace github.com/sambhavdwivediofficial/hostd/shared => ../shared
