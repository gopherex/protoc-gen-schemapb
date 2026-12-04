use std::path::Path;

use prost_reflect::DynamicMessage;
use schemapb::Validate;
use schemapb_prost_conformance::conformance::{other::v1::Ref, v1::*};
use schemapb_prost_conformance::{descriptor_pool, read_message};
use serde::Deserialize;
use serde_json::Value;

#[derive(Deserialize)]
struct Case {
    name: String,
    message: String,
    input: Value,
    #[serde(default)]
    resolve: bool,
}

#[test]
fn validation_and_resolution_match_reference() {
    let cases: Vec<Case> = serde_json::from_str(include_str!("../../cases.json")).unwrap();
    for case in cases {
        match case.message.as_str() {
            "conformance.v1.User" => check::<User>(case),
            "conformance.v1.Address" => check::<Address>(case),
            "conformance.v1.Node" => check::<Node>(case),
            "conformance.v1.Kinds" => check::<Kinds>(case),
            "conformance.v1.Envelope" => check::<Envelope>(case),
            "conformance.v1.Reserved" => check::<Reserved>(case),
            "conformance.v1.Failure" => check::<Failure>(case),
            // prost-build 0.14 cannot generate Edition 2023 types.
            "conformance.edition.v1.Doc" => {}
            unexpected => panic!("no Rust fixture for {unexpected}"),
        }
    }
}

fn check<T: Validate + prost::Message + Default>(case: Case)
where
    T::Model: schemapb::model::Restore<T>,
{
    let msg: T = read_message(&case.message, case.input);
    let res = msg
        .validation_result()
        .unwrap_or_else(|e| panic!("{}: {e}", case.name));
    assert_eq!(res.blocking(), msg.validate().is_err(), "{}", case.name);
    golden(&case.name, "schemapb.ValidationResult", &res);
    if case.resolve {
        let resolved = match msg.resolved() {
            Ok(value) if !res.blocking() => value,
            Err(_) if res.blocking() => msg,
            Ok(_) => panic!("{}: resolved a blocking value", case.name),
            Err(error) => panic!("{}: {error}", case.name),
        };
        golden(&format!("{}.resolved", case.name), &case.message, &resolved);
    }
}

#[test]
fn embedded_schemas_match_reference() {
    let schemas = [
        ("conformance.v1.User", User::validator()),
        ("conformance.v1.User.Settings", user::Settings::validator()),
        ("conformance.v1.Address", Address::validator()),
        ("conformance.v1.Node", Node::validator()),
        ("conformance.v1.Kinds", Kinds::validator()),
        ("conformance.other.v1.Ref", Ref::validator()),
        ("conformance.v1.Envelope", Envelope::validator()),
        ("conformance.v1.Reserved", Reserved::validator()),
        ("conformance.v1.Failure", Failure::validator()),
    ];
    for (name, validator) in schemas {
        golden(
            &format!("schema.{name}"),
            "schemapb.Schema",
            validator.schema(),
        );
    }
}

fn golden(name: &str, message: &str, value: &impl prost::Message) {
    let dir = Path::new(file!()).parent().unwrap().join("../../golden");
    let file = dir.join(format!("{name}.json"));
    let mut expected =
        std::fs::read_to_string(&file).unwrap_or_else(|err| panic!("{}: {err}", file.display()));
    if message == "schemapb.Schema" {
        // These fixtures have only comment-derived descriptions. The Go
        // generator tests explicit descriptions separately; validation and
        // writeback goldens are compared unchanged.
        let mut schema = serde_json::from_str(&expected).unwrap();
        remove_descriptions(&mut schema);
        expected = stable_json(&schema);
    }
    let mut dynamic = DynamicMessage::new(descriptor_pool().get_message_by_name(message).unwrap());
    dynamic.transcode_from(value).unwrap();
    let mut value = serde_json::to_value(dynamic).unwrap();
    normalize_numbers(&mut value);
    assert_eq!(stable_json(&value), expected, "golden {name}");
}

fn stable_json(value: &Value) -> String {
    serde_json::to_string_pretty(value)
        .unwrap()
        .replace('&', "\\u0026")
        .replace('<', "\\u003c")
        .replace('>', "\\u003e")
        + "\n"
}

fn remove_descriptions(value: &mut Value) {
    match value {
        Value::Array(items) => items.iter_mut().for_each(remove_descriptions),
        Value::Object(fields) => {
            fields.remove("description");
            fields.values_mut().for_each(remove_descriptions);
        }
        _ => {}
    }
}

// Go's stableJSON omits a decimal point on integral floats; compare its
// canonical bytes without changing any other part of the protobuf JSON.
fn normalize_numbers(value: &mut Value) {
    match value {
        Value::Array(list) => list.iter_mut().for_each(normalize_numbers),
        Value::Object(map) => map.values_mut().for_each(normalize_numbers),
        Value::Number(n) if n.is_f64() => {
            if let Some(int) = n
                .to_string()
                .strip_suffix(".0")
                .and_then(|s| s.parse::<i64>().ok())
            {
                *n = serde_json::Number::from(int);
            }
        }
        _ => {}
    }
}

#[test]
fn generated_user_id_checks_the_contract_bytes_length() {
    let good = UserId {
        value: prost::bytes::Bytes::from_static(&[1; 16]),
    };
    assert!(good.validate().is_ok());
    let bad = UserId {
        value: prost::bytes::Bytes::from_static(&[1; 15]),
    };
    assert!(bad.validation_result().unwrap().blocking());
}

#[test]
fn proto2_default_does_not_hide_absence() {
    let absent = Presence::default();
    assert_eq!(absent.value(), "proto-default");
    assert_eq!(
        absent.resolved().unwrap().value.as_deref(),
        Some("schema-default")
    );
    assert!(absent.value.is_none());
    let explicit_empty = Presence {
        value: Some(String::new()),
    };
    assert!(explicit_empty.validation_result().unwrap().blocking());
}

#[test]
fn annotated_any_requires_the_type_url_declared_by_the_schema() {
    let mut input: Envelope = read_message(
        "conformance.v1.Envelope",
        serde_json::json!({"payload": {"@type": "type.googleapis.com/conformance.other.v1.Ref", "id": "ref"}, "slug": "example"}),
    );
    assert!(input.validate().is_ok());
    input.payload.as_mut().unwrap().type_url = "types.example.test/conformance.other.v1.Ref".into();
    let result = input.validation_result().unwrap();
    assert!(result.blocking());
    assert_eq!(result.errors.len(), 1);
    assert_eq!(result.errors[0].path, "payload");
}

#[test]
fn generated_partial_update() {
    let mut msg: UpdateSettingsRequest = read_message(
        "conformance.v1.UpdateSettingsRequest",
        serde_json::json!({ "settings": { "language": "ru" }, "updateMask": "language" }),
    );
    msg.validate().unwrap();
    assert_eq!(msg.resolved().unwrap(), msg);
    msg.update_mask.as_mut().unwrap().paths = vec!["unknown".into()];
    let result = msg.validation_result().unwrap();
    assert_eq!(result.errors.len(), 1);
    assert_eq!(result.errors[0].path, "update_mask");
    assert_eq!(
        result.errors[0].code(),
        schemapb::ErrorCode::InvalidFieldMask
    );
}
