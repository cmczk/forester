package desktop

import "changeme/internal/project"

func (s *ProjectService) TimerAudioFiles(path string) ([]string, error) {
	s.archiveMu.Lock()
	defer s.archiveMu.Unlock()
	return project.TimerAudioFiles(path)
}

func (s *ProjectService) ImportTimerAudio(path, name, encoded string) (string, error) {
	s.archiveMu.Lock()
	defer s.archiveMu.Unlock()
	return project.ImportTimerAudio(path, name, encoded)
}

func (s *ProjectService) TimerAudioSource(path, name string) (string, error) {
	s.archiveMu.Lock()
	defer s.archiveMu.Unlock()
	return project.TimerAudioSource(path, name)
}
