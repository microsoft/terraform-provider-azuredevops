package taskagent

import (
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/taskagent"
	"github.com/stretchr/testify/require"
)

func testKeyVaultVariableGroup() *taskagent.VariableGroup {
	vault := "example-kv"
	endpointID := uuid.New()
	return &taskagent.VariableGroup{
		ProviderData: taskagent.AzureKeyVaultVariableGroupProviderData{
			Vault:             &vault,
			ServiceEndpointId: &endpointID,
		},
	}
}

func TestFlattenKeyVault_ImportDefaultsSearchDepth(t *testing.T) {
	// Import: no prior key_vault block in state.
	d := schema.TestResourceDataRaw(t, ResourceVariableGroup().Schema, map[string]interface{}{})

	flattened, err := flattenKeyVault(d, testKeyVaultVariableGroup())
	require.NoError(t, err)

	keyVault := flattened.([]map[string]interface{})
	require.Len(t, keyVault, 1)
	require.Equal(t, 20, keyVault[0]["search_depth"])
}

func TestFlattenKeyVault_KeepsPriorSearchDepth(t *testing.T) {
	d := schema.TestResourceDataRaw(t, ResourceVariableGroup().Schema, map[string]interface{}{
		"key_vault": []interface{}{
			map[string]interface{}{
				"name":                "example-kv",
				"service_endpoint_id": uuid.New().String(),
				"search_depth":        5,
			},
		},
	})

	flattened, err := flattenKeyVault(d, testKeyVaultVariableGroup())
	require.NoError(t, err)

	keyVault := flattened.([]map[string]interface{})
	require.Len(t, keyVault, 1)
	require.Equal(t, 5, keyVault[0]["search_depth"])
}
