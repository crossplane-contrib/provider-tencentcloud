/*
Copyright 2021 Upbound Inc.
*/

package config

import (
	// Note(turkenh): we are importing this to embed provider schema document
	_ "embed"
	"encoding/json"

	"github.com/crossplane-contrib/provider-tencentcloud/config/apigateway"
	"github.com/crossplane-contrib/provider-tencentcloud/config/as"
	"github.com/crossplane-contrib/provider-tencentcloud/config/cam"
	"github.com/crossplane-contrib/provider-tencentcloud/config/cat"
	"github.com/crossplane-contrib/provider-tencentcloud/config/cbs"
	"github.com/crossplane-contrib/provider-tencentcloud/config/ccn"
	"github.com/crossplane-contrib/provider-tencentcloud/config/cdh"
	"github.com/crossplane-contrib/provider-tencentcloud/config/cdn"
	"github.com/crossplane-contrib/provider-tencentcloud/config/cfs"
	"github.com/crossplane-contrib/provider-tencentcloud/config/clb"
	"github.com/crossplane-contrib/provider-tencentcloud/config/cls"
	"github.com/crossplane-contrib/provider-tencentcloud/config/cos"
	"github.com/crossplane-contrib/provider-tencentcloud/config/cvm"
	"github.com/crossplane-contrib/provider-tencentcloud/config/cynosdb"
	"github.com/crossplane-contrib/provider-tencentcloud/config/dayu"
	"github.com/crossplane-contrib/provider-tencentcloud/config/dcdb"
	"github.com/crossplane-contrib/provider-tencentcloud/config/dnspod"
	"github.com/crossplane-contrib/provider-tencentcloud/config/elasticsearch"
	"github.com/crossplane-contrib/provider-tencentcloud/config/emr"
	"github.com/crossplane-contrib/provider-tencentcloud/config/eni"
	"github.com/crossplane-contrib/provider-tencentcloud/config/gaap"
	"github.com/crossplane-contrib/provider-tencentcloud/config/kafka"
	"github.com/crossplane-contrib/provider-tencentcloud/config/kms"
	"github.com/crossplane-contrib/provider-tencentcloud/config/lighthouse"
	"github.com/crossplane-contrib/provider-tencentcloud/config/mariadb"
	"github.com/crossplane-contrib/provider-tencentcloud/config/mongodb"
	"github.com/crossplane-contrib/provider-tencentcloud/config/monitor"
	"github.com/crossplane-contrib/provider-tencentcloud/config/mysql"
	"github.com/crossplane-contrib/provider-tencentcloud/config/postgresql"
	"github.com/crossplane-contrib/provider-tencentcloud/config/privatedns"
	"github.com/crossplane-contrib/provider-tencentcloud/config/redis"
	"github.com/crossplane-contrib/provider-tencentcloud/config/scf"
	"github.com/crossplane-contrib/provider-tencentcloud/config/ses"
	"github.com/crossplane-contrib/provider-tencentcloud/config/sms"
	"github.com/crossplane-contrib/provider-tencentcloud/config/sqlserver"
	"github.com/crossplane-contrib/provider-tencentcloud/config/ssl"
	"github.com/crossplane-contrib/provider-tencentcloud/config/ssm"
	"github.com/crossplane-contrib/provider-tencentcloud/config/tcaplus"
	"github.com/crossplane-contrib/provider-tencentcloud/config/tcm"
	"github.com/crossplane-contrib/provider-tencentcloud/config/tcmq"
	"github.com/crossplane-contrib/provider-tencentcloud/config/tcr"
	"github.com/crossplane-contrib/provider-tencentcloud/config/tdmq"
	"github.com/crossplane-contrib/provider-tencentcloud/config/tem"
	"github.com/crossplane-contrib/provider-tencentcloud/config/teo"
	"github.com/crossplane-contrib/provider-tencentcloud/config/tke"
	"github.com/crossplane-contrib/provider-tencentcloud/config/vod"
	"github.com/crossplane-contrib/provider-tencentcloud/config/vpc"

	ujconfig "github.com/crossplane/upjet/pkg/config"
	tfschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	resourcePrefix = "tencentcloud"
	modulePath     = "github.com/crossplane-contrib/provider-tencentcloud"
)

var resourceKindOverrides = map[string]string{
	"tencentcloud_as_scaling_group_status":                "ScalingGroupStatusConfig",
	"tencentcloud_identity_center_scim_credential_status": "CenterScimCredentialStatusConfig",
	"tencentcloud_monitor_tmp_multiple_writes_list":       "TmpMultipleWritesListConfig",
	"tencentcloud_wedata_data_source":                     "DataSourceConfig",
}

func withKindOverrides() ujconfig.ResourceOption {
	return func(r *ujconfig.Resource) {
		if k, ok := resourceKindOverrides[r.Name]; ok {
			r.Kind = k
		}
	}
}

//go:embed schema.json
var providerSchema string

//go:embed provider-metadata.yaml
var providerMetadata string

// GetProvider returns provider configuration
func GetProvider() *ujconfig.Provider {
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		ujconfig.WithRootGroup("tencentcloud.crossplane.io"),
		ujconfig.WithIncludeList(ExternalNameConfigured()),
		ujconfig.WithFeaturesPackage("internal/features"),
		ujconfig.WithDefaultResourceOptions(
			ExternalNameConfigurations(),
			withNestedAttributeSupport(providerSchema),
			withKindOverrides(),
		))

	for _, configure := range []func(provider *ujconfig.Provider){
		// add custom config functions
		apigateway.Configure,
		as.Configure,
		cam.Configure,
		cat.Configure,
		cbs.Configure,
		ccn.Configure,
		cdh.Configure,
		cdn.Configure,
		cfs.Configure,
		clb.Configure,
		cls.Configure,
		cos.Configure,
		cvm.Configure,
		cynosdb.Configure,
		dayu.Configure,
		dcdb.Configure,
		dnspod.Configure,
		elasticsearch.Configure,
		emr.Configure,
		eni.Configure,
		gaap.Configure,
		kafka.Configure,
		kms.Configure,
		lighthouse.Configure,
		mariadb.Configure,
		mongodb.Configure,
		monitor.Configure,
		mysql.Configure,
		postgresql.Configure,
		privatedns.Configure,
		redis.Configure,
		scf.Configure,
		ses.Configure,
		sms.Configure,
		sqlserver.Configure,
		ssl.Configure,
		ssm.Configure,
		tcaplus.Configure,
		tcm.Configure,
		tcmq.Configure,
		tcr.Configure,
		tdmq.Configure,
		tem.Configure,
		teo.Configure,
		tke.Configure,
		vod.Configure,
		vpc.Configure,
	} {
		configure(pc)
	}

	pc.ConfigureResources()
	return pc
}

type rawProviderSchemas struct {
	ProviderSchemas map[string]struct {
		ResourceSchemas map[string]struct {
			Block *rawSchemaBlock `json:"block"`
		} `json:"resource_schemas"`
	} `json:"provider_schemas"`
}

type rawSchemaBlock struct {
	Attributes map[string]rawSchemaAttribute `json:"attributes"`
	BlockTypes map[string]struct {
		Block *rawSchemaBlock `json:"block"`
	} `json:"block_types"`
}

type rawSchemaAttribute struct {
	Type        json.RawMessage `json:"type"`
	NestedType  *rawNestedType  `json:"nested_type"`
	Description string          `json:"description"`
	Optional    bool            `json:"optional"`
	Required    bool            `json:"required"`
	Computed    bool            `json:"computed"`
	Sensitive   bool            `json:"sensitive"`
	Deprecated  bool            `json:"deprecated"`
}

type rawNestedType struct {
	Attributes  map[string]rawSchemaAttribute `json:"attributes"`
	NestingMode string                        `json:"nesting_mode"`
}

// withNestedAttributeSupport restores Terraform plugin-framework nested
// attributes that upjet's terraform-json conversion leaves as TypeInvalid.
func withNestedAttributeSupport(rawSchema string) ujconfig.ResourceOption {
	var ps rawProviderSchemas
	if err := json.Unmarshal([]byte(rawSchema), &ps); err != nil {
		panic(err)
	}
	blocks := make(map[string]*rawSchemaBlock)
	for _, schemaSet := range ps.ProviderSchemas {
		for name, res := range schemaSet.ResourceSchemas {
			blocks[name] = res.Block
		}
	}
	return func(r *ujconfig.Resource) {
		if r.TerraformResource == nil {
			return
		}
		b, ok := blocks[r.Name]
		if !ok || b == nil {
			return
		}
		normalizeRawBlock(b, r.TerraformResource.Schema)
	}
}

func normalizeRawBlock(raw *rawSchemaBlock, schemas map[string]*tfschema.Schema) {
	if raw == nil || schemas == nil {
		return
	}
	for name, attr := range raw.Attributes {
		if attr.NestedType == nil {
			continue
		}
		if _, ok := schemas[name]; !ok {
			continue
		}
		schemas[name] = nestedAttributeSchema(attr)
	}
	for name, blockType := range raw.BlockTypes {
		s, ok := schemas[name]
		if !ok || s == nil {
			continue
		}
		res, ok := s.Elem.(*tfschema.Resource)
		if !ok || res == nil || blockType.Block == nil {
			continue
		}
		normalizeRawBlock(blockType.Block, res.Schema)
	}
}

func nestedAttributeSchema(attr rawSchemaAttribute) *tfschema.Schema {
	s := &tfschema.Schema{
		Description: attr.Description,
		Optional:    attr.Optional,
		Required:    attr.Required,
		Computed:    attr.Computed,
		Sensitive:   attr.Sensitive,
	}
	if attr.NestedType == nil {
		return s
	}
	res := &tfschema.Resource{
		Schema: make(map[string]*tfschema.Schema, len(attr.NestedType.Attributes)),
	}
	for name, child := range attr.NestedType.Attributes {
		if child.NestedType != nil {
			res.Schema[name] = nestedAttributeSchema(child)
			continue
		}
		cs := rawTypeSchema(child.Type)
		cs.Description = child.Description
		cs.Optional = child.Optional
		cs.Required = child.Required
		cs.Computed = child.Computed
		cs.Sensitive = child.Sensitive
		res.Schema[name] = cs
	}
	switch attr.NestedType.NestingMode {
	case "set":
		s.Type = tfschema.TypeSet
		s.Elem = res
	case "map":
		s.Type = tfschema.TypeMap
		s.Elem = res
	case "single":
		s.Type = tfschema.TypeList
		s.Elem = res
		s.MaxItems = 1
		if s.Required {
			s.MinItems = 1
		}
	default:
		s.Type = tfschema.TypeList
		s.Elem = res
	}
	return s
}

func rawTypeSchema(raw json.RawMessage) *tfschema.Schema {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return &tfschema.Schema{Type: tfschema.TypeString}
	}
	return rawTypeValueSchema(v)
}

func rawTypeValueSchema(v any) *tfschema.Schema {
	switch tv := v.(type) {
	case string:
		switch tv {
		case "string":
			return &tfschema.Schema{Type: tfschema.TypeString}
		case "number":
			return &tfschema.Schema{Type: tfschema.TypeFloat}
		case "bool":
			return &tfschema.Schema{Type: tfschema.TypeBool}
		}
	case []any:
		if len(tv) == 2 {
			kind, _ := tv[0].(string)
			switch kind {
			case "list":
				return &tfschema.Schema{Type: tfschema.TypeList, Elem: rawTypeValueSchema(tv[1])}
			case "set":
				return &tfschema.Schema{Type: tfschema.TypeSet, Elem: rawTypeValueSchema(tv[1])}
			case "map":
				return &tfschema.Schema{Type: tfschema.TypeMap, Elem: rawTypeValueSchema(tv[1])}
			}
		}
	}
	return &tfschema.Schema{Type: tfschema.TypeString}
}
