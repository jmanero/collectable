-- Create object tables and indexes
CREATE TABLE object_types (
  id        bigint PRIMARY KEY,
  tenant_id bigint NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,

  name VARCHAR(255) NOT NULL,
  icon VARCHAR(255) NOT NULL
);

CREATE TABLE object_attributes (
  id      bigint PRIMARY KEY,
  type_id bigint NOT NULL REFERENCES object_types(id),

  name VARCHAR(255) NOT NULL,
  type VARCHAR(255) NOT NULL
);

CREATE TABLE objects (
  id        bigint PRIMARY KEY,
  tenant_id bigint NOT NULL     REFERENCES tenants(id)      ON DELETE CASCADE,
  parent_id bigint DEFAULT null REFERENCES objects(id)      ON DELETE CASCADE,
  type_id   bigint NOT NULL     REFERENCES object_types(id) ON DELETE RESTRICT,

  name VARCHAR(255) NOT NULL
);

CREATE TABLE object_attribute_values (
  id            bigint PRIMARY KEY,
  object_id     bigint NOT NULL REFERENCES objects(id)            ON DELETE CASCADE,
  attribute_id  bigint NOT NULL REFERENCES object_attributes(id)  ON DELETE RESTRICT,

  value VARCHAR(255) NOT NULL
);
