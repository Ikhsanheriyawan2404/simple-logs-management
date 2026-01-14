package reader

import (
  "bufio"
  "context"
  "encoding/json"
  "errors"
  "io"
  "os"
  "path/filepath"
  "strings"
  "time"
)

type ContainerFilter struct {
  Name string
  ID   string
}

type LogSource struct {
  Path          string
  ContainerID   string
  ContainerName string
}

type dockerConfig struct {
  Name string `json:"Name"`
}

func ResolveLogFiles(containersDir string, filter ContainerFilter) ([]LogSource, error) {
  if filter.ID == "" && filter.Name == "" {
    return nil, errors.New("container filter required")
  }
  if filter.ID != "" {
    logPath := filepath.Join(containersDir, filter.ID, filter.ID+"-json.log")
    if _, err := os.Stat(logPath); err != nil {
      return nil, err
    }
    return []LogSource{{
      Path:          logPath,
      ContainerID:   filter.ID,
      ContainerName: readContainerName(containersDir, filter.ID),
    }}, nil
  }

  if filter.Name != "" {
    return findByName(containersDir, filter.Name)
  }
  return nil, errors.New("container filter required")
}

func findByName(containersDir, name string) ([]LogSource, error) {
  pattern := filepath.Join(containersDir, "*", "config.v2.json")
  matches, err := filepath.Glob(pattern)
  if err != nil {
    return nil, err
  }

  targetName := name
  if !strings.HasPrefix(targetName, "/") {
    targetName = "/" + targetName
  }

  var out []LogSource
  for _, cfgPath := range matches {
    data, err := os.ReadFile(cfgPath)
    if err != nil {
      continue
    }
    var cfg dockerConfig
    if err := json.Unmarshal(data, &cfg); err != nil {
      continue
    }
    if cfg.Name == targetName {
      containerID := filepath.Base(filepath.Dir(cfgPath))
      logPath := filepath.Join(containersDir, containerID, containerID+"-json.log")
      out = append(out, LogSource{
        Path:          logPath,
        ContainerID:   containerID,
        ContainerName: strings.TrimPrefix(cfg.Name, "/"),
      })
    }
  }

  if len(out) == 0 {
    return nil, errors.New("container name not found")
  }
  return out, nil
}

func readContainerName(containersDir, containerID string) string {
  cfgPath := filepath.Join(containersDir, containerID, "config.v2.json")
  data, err := os.ReadFile(cfgPath)
  if err != nil {
    return ""
  }

  var cfg dockerConfig
  if err := json.Unmarshal(data, &cfg); err != nil {
    return ""
  }
  return strings.TrimPrefix(cfg.Name, "/")
}

func TailFile(ctx context.Context, path string, startAtEnd bool, poll time.Duration, handle func(line string)) error {
  file, err := os.Open(path)
  if err != nil {
    return err
  }
  defer file.Close()

  if startAtEnd {
    if _, err := file.Seek(0, io.SeekEnd); err != nil {
      return err
    }
  }

  reader := bufio.NewReader(file)

  for {
    select {
    case <-ctx.Done():
      return nil
    default:
    }

    line, err := reader.ReadString('\n')
    if err == nil {
      handle(line)
      continue
    }

    if errors.Is(err, io.EOF) {
      time.Sleep(poll)
      rotated, rerr := fileRotated(file, path)
      if rerr == nil && rotated {
        file.Close()
        file, err = os.Open(path)
        if err != nil {
          return err
        }
        reader = bufio.NewReader(file)
      }
      continue
    }

    return err
  }
}

func fileRotated(file *os.File, path string) (bool, error) {
  cur, err := file.Seek(0, io.SeekCurrent)
  if err != nil {
    return false, err
  }
  info, err := os.Stat(path)
  if err != nil {
    return false, err
  }
  if info.Size() < cur {
    return true, nil
  }
  return false, nil
}
