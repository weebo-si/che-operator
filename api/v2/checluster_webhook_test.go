//
// Copyright (c) 2019-2026 Red Hat, Inc.
// This program and the accompanying materials are made
// available under the terms of the Eclipse Public License 2.0
// which is available at https://www.eclipse.org/legal/epl-2.0/
//
// SPDX-License-Identifier: EPL-2.0
//
// Contributors:
//   Red Hat, Inc. - initial API and implementation
//

package v2

import (
	"context"
	"errors"
	"testing"

	"github.com/eclipse-che/che-operator/pkg/common/clusterapi"
	"github.com/eclipse-che/che-operator/pkg/common/constants"
	"github.com/eclipse-che/che-operator/pkg/common/infrastructure"
	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
)

func TestValidateScmSecrets(t *testing.T) {
	githubSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "eclipse-che",
			Name:      "github-scm-secret",
		},
		Data: map[string][]byte{
			"id":     []byte("id"),
			"secret": []byte("secret"),
		},
	}
	err := clusterapi.Get().Client.Create(context.TODO(), githubSecret)
	assert.Nil(t, err)

	gitlabSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "eclipse-che",
			Name:      "gitlab-scm-secret",
			Annotations: map[string]string{
				constants.CheEclipseOrgScmServerEndpoint: "gitlab-endpoint-secret",
			},
		},
		Data: map[string][]byte{
			"id":     []byte("id"),
			"secret": []byte("secret"),
		},
	}
	err = clusterapi.Get().Client.Create(context.TODO(), gitlabSecret)
	assert.Nil(t, err)

	bitbucketSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "eclipse-che",
			Name:      "bitbucket-scm-secret",
		},
		Data: map[string][]byte{
			"private.key":  []byte("id"),
			"consumer.key": []byte("secret"),
		},
	}
	err = clusterapi.Get().Client.Create(context.TODO(), bitbucketSecret)
	assert.Nil(t, err)

	checluster := &CheCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "eclipse-che",
			Namespace: "eclipse-che",
		},
		Spec: CheClusterSpec{
			Networking: CheClusterSpecNetworking{Domain: "example.com"},
			GitServices: CheClusterGitServices{
				GitHub: []GitHubService{
					{
						SecretName: "github-scm-secret",
						Endpoint:   "github-endpoint",
					},
				},
				GitLab: []GitLabService{
					{
						SecretName: "gitlab-scm-secret",
						Endpoint:   "gitlab-endpoint-checluster",
					},
				},
				BitBucket: []BitBucketService{
					{
						SecretName: "bitbucket-scm-secret",
					},
				},
			},
		},
	}

	cheClusterValidator := CheClusterValidator{}

	_, err = cheClusterValidator.ValidateCreate(context.TODO(), checluster)
	assert.Nil(t, err)

	secret := &corev1.Secret{}

	key := client.ObjectKey{Namespace: "eclipse-che", Name: "github-scm-secret"}
	err = clusterapi.Get().NonCachingClient.Get(context.TODO(), key, secret)

	assert.Nil(t, err)
	assert.Equal(t, "github", secret.Annotations[constants.CheEclipseOrgOAuthScmServer])
	assert.Equal(t, "github-endpoint", secret.Annotations[constants.CheEclipseOrgScmServerEndpoint])
	assert.Equal(t, constants.OAuthScmConfiguration, secret.Labels[constants.KubernetesComponentLabelKey])
	assert.Equal(t, constants.CheEclipseOrg, secret.Labels[constants.KubernetesPartOfLabelKey])

	key = client.ObjectKey{Namespace: "eclipse-che", Name: "gitlab-scm-secret"}
	err = clusterapi.Get().NonCachingClient.Get(context.TODO(), key, secret)

	assert.Nil(t, err)
	assert.Equal(t, "gitlab", secret.Annotations[constants.CheEclipseOrgOAuthScmServer])
	assert.Equal(t, "gitlab-endpoint-secret", secret.Annotations[constants.CheEclipseOrgScmServerEndpoint])
	assert.Equal(t, constants.OAuthScmConfiguration, secret.Labels[constants.KubernetesComponentLabelKey])
	assert.Equal(t, constants.CheEclipseOrg, secret.Labels[constants.KubernetesPartOfLabelKey])

	key = client.ObjectKey{Namespace: "eclipse-che", Name: "bitbucket-scm-secret"}
	err = clusterapi.Get().NonCachingClient.Get(context.TODO(), key, secret)

	assert.Nil(t, err)
	assert.Equal(t, "bitbucket", secret.Annotations[constants.CheEclipseOrgOAuthScmServer])
	assert.Empty(t, secret.Annotations[constants.CheEclipseOrgScmServerEndpoint])
	assert.Equal(t, constants.OAuthScmConfiguration, secret.Labels[constants.KubernetesComponentLabelKey])
	assert.Equal(t, constants.CheEclipseOrg, secret.Labels[constants.KubernetesPartOfLabelKey])
}

func TestValidateOpenVSXClaimSize(t *testing.T) {
	cheClusterValidator := CheClusterValidator{}

	checluster := &CheCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "eclipse-che",
			Namespace: "eclipse-che",
		},
		Spec: CheClusterSpec{
			Networking: CheClusterSpecNetworking{Domain: "example.com"},
			Components: CheClusterComponents{
				OpenVSXRegistry: OpenVSXRegistry{
					Database: &OpenVSXDatabase{
						Storage: &PVC{ClaimSize: "5Gi"},
					},
					Server: &OpenVSXServer{
						Storage: &PVC{ClaimSize: "4Gi"},
					},
				},
			},
		},
	}

	err := cheClusterValidator.validate(context.TODO(), checluster)
	assert.NoError(t, err)
}

func TestValidateOpenVSXServerClaimSizeInvalid(t *testing.T) {
	cheClusterValidator := CheClusterValidator{}

	checluster := &CheCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "eclipse-che",
			Namespace: "eclipse-che",
		},
		Spec: CheClusterSpec{
			Networking: CheClusterSpecNetworking{Domain: "example.com"},
			Components: CheClusterComponents{
				OpenVSXRegistry: OpenVSXRegistry{
					Server: &OpenVSXServer{
						Storage: &PVC{ClaimSize: "A"},
					},
				},
			},
		},
	}

	err := cheClusterValidator.validate(context.TODO(), checluster)
	assert.Error(t, err)
}

func TestValidateOpenVSXSDatabaseClaimSizeInvalid(t *testing.T) {
	cheClusterValidator := CheClusterValidator{}

	checluster := &CheCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "eclipse-che",
			Namespace: "eclipse-che",
		},
		Spec: CheClusterSpec{
			Networking: CheClusterSpecNetworking{Domain: "example.com"},
			Components: CheClusterComponents{
				OpenVSXRegistry: OpenVSXRegistry{
					Database: &OpenVSXDatabase{
						Storage: &PVC{ClaimSize: "B"},
					},
				},
			},
		},
	}

	err := cheClusterValidator.validate(context.TODO(), checluster)
	assert.Error(t, err)
}

func TestValidateOpenVSXCredentialsSecret(t *testing.T) {
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "eclipse-che",
			Name:      "openvsx-credentials",
		},
		Data: map[string][]byte{
			"database-user":           []byte("user"),
			"database-password":       []byte("password"),
			"database-name":           []byte("openvsx"),
			"openvsx-publisher-name":  []byte("pub"),
			"openvsx-publisher-token": []byte("pub-token"),
			"openvsx-admin-name":      []byte("admin"),
			"openvsx-admin-token":     []byte("admin-token"),
		},
	}
	err := clusterapi.Get().Client.Create(context.TODO(), secret)
	assert.NoError(t, err)

	cheClusterValidator := CheClusterValidator{}
	credentialsSecretName := "openvsx-credentials"
	checluster := &CheCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "eclipse-che",
			Namespace: "eclipse-che",
		},
		Spec: CheClusterSpec{
			Networking: CheClusterSpecNetworking{Domain: "example.com"},
			Components: CheClusterComponents{
				OpenVSXRegistry: OpenVSXRegistry{
					CredentialsSecretName: &credentialsSecretName,
				},
			},
		},
	}

	err = cheClusterValidator.validate(context.TODO(), checluster)
	assert.NoError(t, err)
}

func TestValidateOpenVSXCredentialsSecretMissingKeys(t *testing.T) {
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "eclipse-che",
			Name:      "openvsx-credentials-incomplete",
		},
		Data: map[string][]byte{
			"database-user": []byte("user"),
		},
	}
	err := clusterapi.Get().Client.Create(context.TODO(), secret)
	assert.NoError(t, err)

	cheClusterValidator := CheClusterValidator{}
	credentialsSecretName := "openvsx-credentials-incomplete"
	checluster := &CheCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "eclipse-che",
			Namespace: "eclipse-che",
		},
		Spec: CheClusterSpec{
			Networking: CheClusterSpecNetworking{Domain: "example.com"},
			Components: CheClusterComponents{
				OpenVSXRegistry: OpenVSXRegistry{
					CredentialsSecretName: &credentialsSecretName,
				},
			},
		},
	}

	err = cheClusterValidator.validate(context.TODO(), checluster)
	assert.Error(t, err)
}

func TestValidateScmSecretsShouldThrowError(t *testing.T) {
	checluster := &CheCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "eclipse-che",
			Namespace: "eclipse-che",
		},
		Spec: CheClusterSpec{
			Networking: CheClusterSpecNetworking{Domain: "example.com"},
			GitServices: CheClusterGitServices{
				GitHub: []GitHubService{
					{
						SecretName: "github-scm-secret-with-errors",
					},
				},
			},
		},
	}

	cheClusterValidator := CheClusterValidator{}
	_, err := cheClusterValidator.ValidateCreate(context.TODO(), checluster)
	assert.Error(t, err)
	assert.Equal(t, "secret 'github-scm-secret-with-errors' not found", err.Error())

	githubSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "eclipse-che",
			Name:      "github-scm-secret-with-errors",
		},
	}

	err = clusterapi.Get().Client.Create(context.TODO(), githubSecret)
	assert.Nil(t, err)

	_, err = cheClusterValidator.ValidateCreate(context.TODO(), checluster)
	assert.Error(t, err)
	assert.Equal(t, "mandatory keys [id, secret] not found in secret github-scm-secret-with-errors", err.Error())
}

func TestValidateForgejoScmSecrets(t *testing.T) {
	namespace := "eclipse-che-forgejo"

	newCheCluster := func(secretNames ...string) *CheCluster {
		forgejo := []ForgejoService{}
		for _, secretName := range secretNames {
			forgejo = append(forgejo, ForgejoService{SecretName: secretName})
		}
		return &CheCluster{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "eclipse-che",
				Namespace: namespace,
			},
			Spec: CheClusterSpec{
				Networking: CheClusterSpecNetworking{Domain: "example.com"},
				GitServices: CheClusterGitServices{
					Forgejo: forgejo,
				},
			},
		}
	}

	createSecret := func(name string, annotations map[string]string, data map[string][]byte) {
		secret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Namespace:   namespace,
				Name:        name,
				Annotations: annotations,
			},
			Data: data,
		}
		err := clusterapi.Get().Client.Create(context.TODO(), secret)
		assert.NoError(t, err)
	}

	deleteSecret := func(name string) {
		err := clusterapi.Get().Client.Delete(context.TODO(), &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace}})
		assert.NoError(t, err)
	}

	validData := map[string][]byte{
		"id":     []byte("id"),
		"secret": []byte("secret"),
	}

	cheClusterValidator := CheClusterValidator{}

	t.Run("missing keys", func(t *testing.T) {
		createSecret("forgejo-missing-keys",
			map[string]string{constants.CheEclipseOrgScmServerEndpoint: "https://forgejo.example.com"},
			map[string][]byte{"id": []byte("id")})

		defer deleteSecret("forgejo-missing-keys")

		_, err := cheClusterValidator.ValidateUpdate(context.TODO(), nil, newCheCluster("forgejo-missing-keys"))
		assert.Error(t, err)
		assert.Equal(t, "mandatory keys [id, secret] not found in secret forgejo-missing-keys", err.Error())
	})

	t.Run("missing endpoint annotation", func(t *testing.T) {
		createSecret("forgejo-missing-endpoint", nil, validData)

		defer deleteSecret("forgejo-missing-endpoint")

		_, err := cheClusterValidator.ValidateUpdate(context.TODO(), nil, newCheCluster("forgejo-missing-endpoint"))
		assert.Error(t, err)
		assert.Equal(t, "annotation 'che.eclipse.org/scm-server-endpoint' not found in secret forgejo-missing-endpoint", err.Error())
	})

	t.Run("valid secret", func(t *testing.T) {
		createSecret("forgejo-valid",
			map[string]string{constants.CheEclipseOrgScmServerEndpoint: "https://forgejo.example.com"},
			validData)

		defer deleteSecret("forgejo-valid")

		warnings, err := cheClusterValidator.ValidateUpdate(context.TODO(), nil, newCheCluster("forgejo-valid"))
		assert.NoError(t, err)
		assert.Empty(t, warnings)

		secret := &corev1.Secret{}
		err = clusterapi.Get().NonCachingClient.Get(context.TODO(), client.ObjectKey{Name: "forgejo-valid", Namespace: namespace}, secret)
		assert.NoError(t, err)
		assert.Equal(t, "forgejo", secret.Annotations[constants.CheEclipseOrgOAuthScmServer])
		assert.Equal(t, "https://forgejo.example.com", secret.Annotations[constants.CheEclipseOrgScmServerEndpoint])
		assert.Equal(t, constants.OAuthScmConfiguration, secret.Labels[constants.KubernetesComponentLabelKey])
		assert.Equal(t, constants.CheEclipseOrg, secret.Labels[constants.KubernetesPartOfLabelKey])
	})

	t.Run("more than two secrets", func(t *testing.T) {
		createSecret("forgejo-valid-1",
			map[string]string{constants.CheEclipseOrgScmServerEndpoint: "https://forgejo-1.example.com"},
			validData)
		createSecret("forgejo-valid-2",
			map[string]string{constants.CheEclipseOrgScmServerEndpoint: "https://forgejo-2.example.com"},
			validData)
		createSecret("forgejo-valid-3",
			map[string]string{constants.CheEclipseOrgScmServerEndpoint: "https://forgejo-3.example.com"},
			validData)

		defer deleteSecret("forgejo-valid-1")
		defer deleteSecret("forgejo-valid-2")
		defer deleteSecret("forgejo-valid-3")

		warnings, err := cheClusterValidator.ValidateUpdate(context.TODO(), nil, newCheCluster("forgejo-valid-1", "forgejo-valid-2"))
		assert.NoError(t, err)
		assert.Empty(t, warnings)

		warnings, err = cheClusterValidator.ValidateUpdate(context.TODO(), nil, newCheCluster("forgejo-valid-1", "forgejo-valid-2", "forgejo-valid-3"))
		assert.NoError(t, err)
		assert.Equal(t, []string{"3 Forgejo OAuth secrets found, che-server only reads the first 2 (sorted by 'che.eclipse.org/scm-server-endpoint' annotation)"}, []string(warnings))
	})
}

func TestValidateForgejoScmSecretMissingEndpointIsNotLabelled(t *testing.T) {
	namespace := "eclipse-che-forgejo-not-labelled"
	secretName := "forgejo-missing-endpoint-not-labelled"

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: namespace,
			Name:      secretName,
		},
		Data: map[string][]byte{
			"id":     []byte("id"),
			"secret": []byte("secret"),
		},
	}
	err := clusterapi.Get().Client.Create(context.TODO(), secret)
	assert.NoError(t, err)
	defer func() {
		err := clusterapi.Get().Client.Delete(context.TODO(), &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: secretName, Namespace: namespace}})
		assert.NoError(t, err)
	}()

	checluster := &CheCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "eclipse-che",
			Namespace: namespace,
		},
		Spec: CheClusterSpec{
			Networking: CheClusterSpecNetworking{Domain: "example.com"},
			GitServices: CheClusterGitServices{
				Forgejo: []ForgejoService{{SecretName: secretName}},
			},
		},
	}

	_, err = (&CheClusterValidator{}).ValidateUpdate(context.TODO(), nil, checluster)
	assert.Error(t, err)
	assert.Equal(t, "annotation 'che.eclipse.org/scm-server-endpoint' not found in secret "+secretName, err.Error())

	secret = &corev1.Secret{}
	err = clusterapi.Get().NonCachingClient.Get(context.TODO(), client.ObjectKey{Name: secretName, Namespace: namespace}, secret)
	assert.NoError(t, err)
	assert.Empty(t, secret.Labels)
	assert.Empty(t, secret.Annotations)
}

func TestForgejoWarningsWhenSecretsCannotBeListed(t *testing.T) {
	api := clusterapi.Get()
	nonCachingClient := api.NonCachingClient
	defer func() { api.NonCachingClient = nonCachingClient }()
	api.NonCachingClient = interceptor.NewClient(nonCachingClient.(client.WithWatch), interceptor.Funcs{
		List: func(ctx context.Context, c client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
			if _, ok := list.(*corev1.SecretList); ok {
				return errors.New("cannot list secrets")
			}
			return c.List(ctx, list, opts...)
		},
	})

	warnings, err := (&CheClusterValidator{}).ValidateUpdate(context.TODO(), nil, &CheCluster{
		ObjectMeta: metav1.ObjectMeta{Name: "eclipse-che", Namespace: "eclipse-che-forgejo-list-error"},
		Spec:       CheClusterSpec{Networking: CheClusterSpecNetworking{Domain: "example.com"}},
	})

	assert.NoError(t, err)
	assert.Empty(t, warnings)
}

func TestValidateNetworkingDomainOnKubernetes(t *testing.T) {
	infrastructure.InitializeForTesting(infrastructure.Kubernetes)

	cheClusterValidator := CheClusterValidator{}

	checluster := &CheCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "eclipse-che",
			Namespace: "eclipse-che",
		},
	}

	err := cheClusterValidator.validate(context.TODO(), checluster)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "spec.networking.domain")

	checluster.Spec.Networking.Domain = "example.com"
	err = cheClusterValidator.validate(context.TODO(), checluster)
	assert.NoError(t, err)
}
