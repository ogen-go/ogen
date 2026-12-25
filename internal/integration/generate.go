package integration

// Sample API matrix:
//
//go:generate go run ../../cmd/ogen -v --clean --config _config/sample_api.yml         --target sample_api         ../../_testdata/positive/sample.json
//go:generate go run ../../cmd/ogen -v --clean --config _config/sample_api_ns.yml      --target sample_api_ns      ../../_testdata/positive/sample.json
//go:generate go run ../../cmd/ogen -v --clean --config _config/sample_api_nc.yml      --target sample_api_nc      ../../_testdata/positive/sample.json
//go:generate go run ../../cmd/ogen -v --clean --config _config/sample_api_nsnc.yml    --target sample_api_nsnc    ../../_testdata/positive/sample.json
//go:generate go run ../../cmd/ogen -v --clean --config _config/sample_api_no_otel.yml --target sample_api_no_otel ../../_testdata/positive/sample.json

//go:generate go run ../../cmd/ogen -v --clean --config _config/errors.yml --target sample_err ../../_testdata/positive/convenient_errors/errors.json
//go:generate go run ../../cmd/ogen -v --clean --config _config/techempower.yml --package techempower --target techempower ../../_testdata/examples/techempower.json

//go:generate go run ../../cmd/ogen -v --clean --config _config/security_reentrant.yml --target security_reentrant ../../_testdata/positive/security.json

// Tests
//
//go:generate go run ../../cmd/ogen -v --clean --target test_webhooks              ../../_testdata/positive/webhooks.json
//go:generate go run ../../cmd/ogen -v --clean --target test_servers               ../../_testdata/positive/servers.json
//go:generate go run ../../cmd/ogen -v --clean --target test_single_endpoint       ../../_testdata/positive/single_endpoint.json
//go:generate go run ../../cmd/ogen -v --clean --target test_span_status           ../../_testdata/positive/span_status.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_http_responses        ../../_testdata/positive/http_responses.json
//go:generate go run ../../cmd/ogen -v --clean --target test_http_responses_accept ../../_testdata/positive/http_responses_accept.json
//go:generate go run ../../cmd/ogen -v --clean --target test_content_type_params   ../../_testdata/positive/content_type_params.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_sum_params            ../../_testdata/positive/sum_params.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_sum_params_null ../../_testdata/positive/sum_params_null.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_duplicate_response_types ../../_testdata/positive/duplicate_response_types.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_sum_type_name_conflict ../../_testdata/positive/sum_type_name_conflict.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_byte_validation       ../../_testdata/positive/byte_validation.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_format_without_type   ../../_testdata/positive/format_without_type.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_recursive_nullable_allof ../../_testdata/positive/recursive_nullable_allof.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_recursive_nullable_first_field ../../_testdata/positive/recursive_nullable_first_field.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_inline_name_conflict ../../_testdata/positive/inline_name_conflict.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_optional_pointer_name_conflict ../../_testdata/positive/optional_pointer_name_conflict.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_http_requests         ../../_testdata/positive/http_requests.json
//go:generate go run ../../cmd/ogen -v --clean --target test_form                  ../../_testdata/positive/form.json
//go:generate go run ../../cmd/ogen -v --clean --target test_parameters            ../../_testdata/positive/parameters.json
//go:generate go run ../../cmd/ogen -v --clean --target test_security              ../../_testdata/positive/security.json
//go:generate go run ../../cmd/ogen -v --clean --target test_sse                   ../../_testdata/positive/sse.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_webhook_security      ../../_testdata/positive/webhook_security.yml
//
//
//go:generate go run ../../cmd/ogen -v --clean --target referenced_path_item ../../_testdata/positive/referenced_pathItem.json
//
//go:generate go run ../../cmd/ogen -v --clean --config _config/allOf.yml --target test_allof ../../_testdata/positive/allOf.yml
//go:generate go run ../../cmd/ogen -v --clean --config _config/anyOf.yml --target test_anyof ../../_testdata/positive/anyOf.json
//go:generate go run ../../cmd/ogen -v --clean --target test_discriminator_mapping ../../_testdata/positive/discriminator_mapping.json
//go:generate go run ../../cmd/ogen -v --clean --target test_nullable_type_discrimination ../../_testdata/positive/nullable_type_discrimination.json
//go:generate go run ../../cmd/ogen -v --clean --target test_optional_type_discrimination ../../_testdata/positive/optional_type_discrimination.json
//go:generate go run ../../cmd/ogen -v --clean --target test_array_object_type_discrimination ../../_testdata/positive/array_object_type_discrimination.json
//go:generate go run ../../cmd/ogen -v --clean --target test_nested_type_discrimination ../../_testdata/positive/nested_type_discrimination.json
//go:generate go run ../../cmd/ogen -v --clean --target test_mixed_discrimination ../../_testdata/positive/mixed_discrimination.json
//go:generate go run ../../cmd/ogen -v --clean --target test_value_based_discrimination ../../_testdata/positive/value_based_discrimination.json
//go:generate go run ../../cmd/ogen -v --clean --config _config/additionalPropertiesPatternProperties.yml --target test_additionalpropertiespatternproperties ../../_testdata/positive/additionalPropertiesPatternProperties.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_deep_object_additional_properties ../../_testdata/positive/deepObjectAdditionalProperties.yml
//go:generate go run ../../cmd/ogen -v --clean --config _config/client_options.yml --target test_client_options ../../_testdata/positive/client_options.json
//go:generate go run ../../cmd/ogen -v --clean --config _config/spec_docs.yml --target test_spec_docs ../../_testdata/positive/single_endpoint.json
//go:generate go run ../../cmd/ogen -v --clean --target test_cors ../../_testdata/positive/cors.yaml
//go:generate go run ../../cmd/ogen -v --clean --target test_additional_operations ../../_testdata/positive/additional_operations.yml
//
//go:generate go run ../../cmd/ogen -v --clean -target test_enum_naming       ../../_testdata/positive/enum_naming.yml
//go:generate go run ../../cmd/ogen -v --clean -target test_naming_extensions ../../_testdata/positive/naming_extensions.json
//go:generate go run ../../cmd/ogen -v --clean -target test_param_naming_extensions ../../_testdata/positive/param_naming_extensions.json
//go:generate go run ../../cmd/ogen -v --clean -target test_type_extension ../../_testdata/positive/type_extension.yml
//go:generate go run ../../cmd/ogen -v --clean -target test_type_extension_name ../../_testdata/positive/type_extension_name.yml
//go:generate go run ../../cmd/ogen -v --clean -target test_time_extension ../../_testdata/positive/time_extension.yml
//go:generate go run ../../cmd/ogen -v --clean -target test_ogen_validate ../../_testdata/positive/ogen_validate.yaml
//go:generate go run ../../cmd/ogen -v --clean --config _config/optional_pointers.yml --target test_optional_pointers ../../_testdata/positive/optional_pointers.yml
//
// Regression test.
//
//go:generate go run ../../cmd/ogen -v --clean --config _config/sample_api_nsnc.yml --target test_unique_mac_addresses ../../_testdata/positive/unique_mac_addresses.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_issue1161 ../../_testdata/positive/issue1161.json
//go:generate go run ../../cmd/ogen -v --clean --target test_issue1495 ../../_testdata/positive/issue1495.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_raw_response ../../_testdata/positive/raw_response.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_non_primitive_enum ../../_testdata/positive/non_primitive_enum.json
//go:generate go run ../../cmd/ogen -v --clean --target test_complex_uniqueitems/generated ../../_testdata/examples/complex-uniqueitems/workflow-status.yaml
//go:generate go run ../../cmd/ogen -v --clean --target test_complex_uniqueitems/generated-deep ../../_testdata/examples/complex-uniqueitems/workflow-deep.yaml
//go:generate go run ../../cmd/ogen -v --clean --target test_complex_uniqueitems/generated-depth-limit ../../_testdata/examples/complex-uniqueitems/depth-limit-test.yaml
//go:generate go run ../../cmd/ogen -v --clean --target test_complex_uniqueitems/generated-integration ../../_testdata/examples/complex-uniqueitems/all-field-types.yaml
//go:generate go run ../../cmd/ogen -v --clean --target test_complex_uniqueitems/generated-jira ../../_testdata/examples/complex-uniqueitems/jira-subset.yaml
//go:generate go run ../../cmd/ogen -v --clean --target test_unique_items_complex ../../_testdata/positive/unique_items_complex.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_nullable_anyof_params ../../_testdata/positive/nullable_anyof_params.json
//go:generate go run ../../cmd/ogen -v --clean --target test_alias_array_defaults ../../_testdata/positive/alias_array_defaults.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_required_nullable_recursive ../../_testdata/positive/required_nullable_recursive.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_ref_overrides ../../_testdata/positive/ref_overrides.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_response_header ../../_testdata/positive/response_header.yaml
//go:generate go run ../../cmd/ogen -v --clean --config _config/security_unsupported.yml --target test_security_unsupported ../../_testdata/positive/security_unsupported.yml
//go:generate go run ../../cmd/ogen -v --clean --config _config/embed_struct_aliases.yml --target test_embed_struct_aliases ../../_testdata/positive/embed_struct_aliases.yml
//go:generate go run ../../cmd/ogen -v --clean --target test_formatted_string_enum ../../_testdata/positive/formatted_string_enum.yml

//go:generate go run ../../cmd/ogen --clean --config _config/sample_api_nsnc.yml --target test_required_recursive ../../_testdata/positive/required_recursive.yml
