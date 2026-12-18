/*
Copyright 2021 The Crossplane Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package teo

import (
	"github.com/crossplane/upjet/pkg/config"
	tfschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const shortGroupTeo = "teo"

// Configure configures the teo group
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("tencentcloud_teo_zone", func(r *config.Resource) {
		r.ExternalName = config.IdentifierFromProvider
		r.ShortGroup = shortGroupTeo
		r.Kind = "Zone"
	})

	p.AddResourceConfigurator("tencentcloud_teo_zone_setting", func(r *config.Resource) {
		r.ExternalName = config.IdentifierFromProvider
		r.ShortGroup = shortGroupTeo
		r.Kind = "ZoneSetting"
		r.References["zone_id"] = config.Reference{
			Type: "Zone",
		}
	})

	p.AddResourceConfigurator("tencentcloud_teo_rule_engine", func(r *config.Resource) {
		r.ExternalName = config.IdentifierFromProvider
		r.ShortGroup = shortGroupTeo
		r.Kind = "RuleEngine"
		r.References["zone_id"] = config.Reference{
			Type: "Zone",
		}
	})

	p.AddResourceConfigurator("tencentcloud_teo_origin_group", func(r *config.Resource) {
		r.ExternalName = config.IdentifierFromProvider
		r.ShortGroup = shortGroupTeo
		r.Kind = "OriginGroup"
		r.References["zone_id"] = config.Reference{
			Type: "Zone",
		}
	})

	p.AddResourceConfigurator("tencentcloud_teo_application_proxy_rule", func(r *config.Resource) {
		r.ExternalName = config.IdentifierFromProvider
		r.ShortGroup = shortGroupTeo
		r.Kind = "ApplicationProxyRule"
		r.References["zone_id"] = config.Reference{
			Type: "Zone",
		}
	})

	// These two resources have very large schemas whose descriptions make
	// their CRDs exceed the etcd/Kubernetes object size limit.
	stripDescriptionsConfigurator(p, "tencentcloud_teo_l7_acc_rule", "L7AccRule")
	stripDescriptionsConfigurator(p, "tencentcloud_teo_l7_acc_rule_v2", "L7AccRuleV2")
}

func stripDescriptionsConfigurator(p *config.Provider, name, kind string) {
	p.AddResourceConfigurator(name, func(r *config.Resource) {
		r.ExternalName = config.IdentifierFromProvider
		r.ShortGroup = shortGroupTeo
		r.Kind = kind
		if r.MetaResource != nil {
			r.MetaResource.Description = ""
			r.MetaResource.ArgumentDocs = nil
		}
		for _, s := range r.TerraformResource.Schema {
			stripSchemaDescription(s)
		}
	})
}

func stripSchemaDescription(s *tfschema.Schema) {
	if s == nil {
		return
	}
	s.Description = ""
	switch e := s.Elem.(type) {
	case *tfschema.Schema:
		stripSchemaDescription(e)
	case *tfschema.Resource:
		if e != nil {
			for _, child := range e.Schema {
				stripSchemaDescription(child)
			}
		}
	}
}
