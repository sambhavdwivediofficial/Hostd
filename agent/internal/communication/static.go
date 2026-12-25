package communication

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/sambhavdwivediofficial/Hostd/agent/internal/docker"
	"github.com/sambhavdwivediofficial/Hostd/shared/proto/agentpb"
)

func (s *Server) DeployStatic(req *agentpb.DeployStaticRequest, stream agentpb.AgentService_DeployStaticServer) error {
	ctx := stream.Context()
	containerName := fmt.Sprintf("hostd-%s", req.DeploymentId)
	imageTag := fmt.Sprintf("hostd/%s:latest", req.DeploymentId)

	send := func(stage, message string, completed, success bool) error {
		return stream.Send(&agentpb.DeployStatus{
			DeploymentId: req.DeploymentId,
			Stage:        stage,
			Message:      message,
			Completed:    completed,
			Success:      success,
		})
	}

	workDir, err := os.MkdirTemp("", "hostd-static-*")
	if err != nil {
		_ = send("failed", err.Error(), true, false)
		return err
	}
	defer os.RemoveAll(workDir)

	if err := send("extracting", "extracting uploaded files", false, false); err != nil {
		return err
	}

	if err := extractZip(req.Archive, workDir); err != nil {
		_ = send("failed", err.Error(), true, false)
		return err
	}

	dockerfile := "FROM nginx:alpine\nCOPY . /usr/share/nginx/html\n"
	if err := os.WriteFile(filepath.Join(workDir, "Dockerfile"), []byte(dockerfile), 0644); err != nil {
		_ = send("failed", err.Error(), true, false)
		return err
	}

	if err := send("building", "building static site image", false, false); err != nil {
		return err
	}

	if err := s.docker.BuildImage(ctx, workDir, imageTag); err != nil {
		_ = send("failed", err.Error(), true, false)
		return err
	}

	if err := send("starting_container", "starting container", false, false); err != nil {
		return err
	}

	if existing, _ := s.docker.FindContainerByName(ctx, containerName); existing != "" {
		_ = s.docker.StopAndRemove(ctx, existing)
	}

	ports := map[string]string{}
	if req.HostPort > 0 {
		ports[fmt.Sprintf("%d", req.HostPort)] = "80"
	}

	containerID, err := s.docker.RunContainer(ctx, docker.ContainerSpec{
		Name:  containerName,
		Image: imageTag,
		Ports: ports,
	})
	if err != nil {
		_ = send("failed", err.Error(), true, false)
		return err
	}

	return send("completed", fmt.Sprintf("container %s is running", containerID), true, true)
}

func extractZip(data []byte, dest string) error {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("invalid zip archive: %w", err)
	}

	cleanDest := filepath.Clean(dest)

	for _, f := range r.File {
		target := filepath.Join(dest, filepath.Clean(f.Name))
		if !strings.HasPrefix(target, cleanDest+string(os.PathSeparator)) {
			continue
		}

		if f.FileInfo().IsDir() {
			os.MkdirAll(target, 0755)
			continue
		}

		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}

		rc, err := f.Open()
		if err != nil {
			return err
		}

		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			rc.Close()
			return err
		}

		_, copyErr := io.Copy(out, rc)
		rc.Close()
		out.Close()
		if copyErr != nil {
			return copyErr
		}
	}

	return nil
}
