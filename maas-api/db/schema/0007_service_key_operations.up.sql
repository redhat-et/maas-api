CREATE UNIQUE INDEX api_keys_service_operation
    ON api_keys (tenant, (labels->>'enmaas.operation_id'))
    WHERE labels->>'enmaas.key_class'='service_account';
