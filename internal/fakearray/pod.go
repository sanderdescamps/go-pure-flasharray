package fakearray

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"
)

func NewPodPost(name string, podPost flashclient.PodPostBody) flashclient.Pod {
	newPod := flashclient.Pod{
		FixedReference: flashclient.FixedReference{
			Id:   uuid.New().String(),
			Name: name,
		},
	}

	if len(podPost.FailoverPreferences) != 0 {
		newPod.FailoverPreferences = podPost.FailoverPreferences
	}
	if podPost.QuotaLimit != nil {
		newPod.QuotaLimit = podPost.QuotaLimit
	}

	if podPost.Source != nil {
		newPod.Source = *podPost.Source
	}

	return newPod
}

func validatePod(pod flashclient.Pod) error {
	if pod.Name == "" {
		return NewPureError("pod name cannot be empty", "")
	}
	if pod.QuotaLimit != nil && (*pod.QuotaLimit < 1*BYTES_IN_MIB || *pod.QuotaLimit > 4*BYTES_IN_PIB) {
		return NewPureError("pod quota limit must be between 1 MiB and 4 PiB", "")
	}
	return nil
}

func (array *Array) GetPod(id string) (*flashclient.Pod, error) {
	for _, pod := range array.Pods {
		if pod.Id == id {
			return pod, nil
		}
	}
	return nil, fmt.Errorf("pod with ID %s not found", id)
}

func (array *Array) GetPods() []flashclient.Pod {
	pods := make([]flashclient.Pod, len(array.Pods))
	for i, pod := range array.Pods {
		pods[i] = *pod
	}
	return pods
}

func (array *Array) GetPodsWithFilter(filter ...Filter[flashclient.Pod]) ([]flashclient.Pod, error) {
	pods := []flashclient.Pod{}
	for _, pod := range array.Pods {
		matches := true
		for _, f := range filter {
			if !f(pod) {
				matches = false
				break
			}
		}
		if matches {
			pods = append(pods, *pod)
		}
	}
	return pods, nil
}

func (array *Array) GetPodsByName(name string) (*flashclient.Pod, error) {
	for _, pod := range array.Pods {
		if pod.Name == name {
			return pod, nil
		}
	}
	return nil, fmt.Errorf("pod with name %s not found", name)
}

func (array *Array) AddPod(pod flashclient.Pod) (*flashclient.Pod, error) {
	for _, p := range array.Pods {
		if p.Name == pod.Name {
			return nil, fmt.Errorf("pod with name %s already exists: %w", pod.Name, ErrAlreadyExists)
		}
	}
	if pod.Id == "" {
		pod.Id = uuid.New().String()
	}
	array.Pods = append(array.Pods, &pod)
	return &pod, nil
}

func (array *Array) CreatePod(name string, podPost flashclient.PodPostBody) (*flashclient.Pod, error) {
	newPod := NewPodPost(name, podPost)
	return array.AddPod(newPod)
}

func (array *Array) UpdatePod(id string, patch flashclient.PodPatchBody) (*flashclient.Pod, error) {
	for i, pod := range array.Pods {
		if pod.Id == id {
			if patch.Name != nil {
				pod.Name = *patch.Name
			}
			if patch.Destroyed != nil {
				pod.Destroyed = *patch.Destroyed
			}
			if patch.Mediator != nil {
				pod.Mediator = patch.Mediator
			}
			if patch.RequestedPromotionState != nil {
				pod.RequestedPromotionState = patch.RequestedPromotionState
			}
			array.Pods[i] = pod
			return pod, nil
		}
	}
	return nil, fmt.Errorf("pod with ID %s not found", id)
}

// Destroy pod
func (array *Array) DestroyPod(id string) error {
	_, err := array.UpdatePod(id, flashclient.PodPatchBody{Destroyed: new(bool)})
	return err
}

func (array *Array) EradicatePod(id string) error {
	for i, pod := range array.Pods {
		if pod.Id == id {
			array.Pods = append(array.Pods[:i], array.Pods[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("pod with ID %s not found", id)
}
