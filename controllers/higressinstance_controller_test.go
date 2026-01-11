package controllers

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/event"
)

func TestHasHigressInstanceAnnotation(t *testing.T) {
	reconciler := &HigressInstanceReconciler{}

	tests := []struct {
		name        string
		annotations map[string]string
		want        bool
	}{
		{
			name: "有正确的 annotation",
			annotations: map[string]string{
				HigressTypeAnnotation: HigressInstanceValue,
			},
			want: true,
		},
		{
			name: "annotation 值不正确",
			annotations: map[string]string{
				HigressTypeAnnotation: "wrong-value",
			},
			want: false,
		},
		{
			name:        "没有 annotation",
			annotations: map[string]string{},
			want:        false,
		},
		{
			name:        "annotations 为 nil",
			annotations: nil,
			want:        false,
		},
		{
			name: "有其他 annotation 但没有目标 annotation",
			annotations: map[string]string{
				"other/annotation": "value",
			},
			want: false,
		},
		{
			name: "有目标 annotation 和其他 annotation",
			annotations: map[string]string{
				HigressTypeAnnotation: HigressInstanceValue,
				"other/annotation":    "value",
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &corev1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Name:        "test-service",
					Namespace:   "default",
					Annotations: tt.annotations,
				},
			}

			got := reconciler.hasHigressInstanceAnnotation(service)
			if got != tt.want {
				t.Errorf("hasHigressInstanceAnnotation() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHigressInstancePredicate_CreateFunc(t *testing.T) {
	reconciler := &HigressInstanceReconciler{}
	predicate := reconciler.higressInstancePredicate()

	tests := []struct {
		name        string
		annotations map[string]string
		want        bool
	}{
		{
			name: "创建带有正确 annotation 的 Service",
			annotations: map[string]string{
				HigressTypeAnnotation: HigressInstanceValue,
			},
			want: true,
		},
		{
			name:        "创建不带 annotation 的 Service",
			annotations: map[string]string{},
			want:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &corev1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Name:        "test-service",
					Namespace:   "default",
					Annotations: tt.annotations,
				},
			}

			e := event.CreateEvent{
				Object: service,
			}

			got := predicate.Create(e)
			if got != tt.want {
				t.Errorf("CreateFunc() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHigressInstancePredicate_UpdateFunc(t *testing.T) {
	reconciler := &HigressInstanceReconciler{}
	predicate := reconciler.higressInstancePredicate()

	tests := []struct {
		name           string
		oldAnnotations map[string]string
		newAnnotations map[string]string
		want           bool
	}{
		{
			name: "新旧都有 annotation",
			oldAnnotations: map[string]string{
				HigressTypeAnnotation: HigressInstanceValue,
			},
			newAnnotations: map[string]string{
				HigressTypeAnnotation: HigressInstanceValue,
			},
			want: true,
		},
		{
			name:           "添加 annotation",
			oldAnnotations: map[string]string{},
			newAnnotations: map[string]string{
				HigressTypeAnnotation: HigressInstanceValue,
			},
			want: true,
		},
		{
			name: "删除 annotation",
			oldAnnotations: map[string]string{
				HigressTypeAnnotation: HigressInstanceValue,
			},
			newAnnotations: map[string]string{},
			want:           true,
		},
		{
			name:           "新旧都没有 annotation",
			oldAnnotations: map[string]string{},
			newAnnotations: map[string]string{},
			want:           false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldService := &corev1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Name:        "test-service",
					Namespace:   "default",
					Annotations: tt.oldAnnotations,
				},
			}

			newService := &corev1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Name:        "test-service",
					Namespace:   "default",
					Annotations: tt.newAnnotations,
				},
			}

			e := event.UpdateEvent{
				ObjectOld: oldService,
				ObjectNew: newService,
			}

			got := predicate.Update(e)
			if got != tt.want {
				t.Errorf("UpdateFunc() = %v, want %v", got, tt.want)
			}
		})
	}
}

