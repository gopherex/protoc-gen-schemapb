use std::hint::black_box;

use criterion::{criterion_group, criterion_main, Criterion};
use schemapb::Validate;
use schemapb_prost_conformance::{
    conformance::v1::{User, UserId},
    read_message,
};

fn validate(c: &mut Criterion) {
    let id = UserId {
        value: prost::bytes::Bytes::from_static(&[1; 16]),
    };
    let cases: serde_json::Value = serde_json::from_str(include_str!("../../cases.json")).unwrap();
    let input = cases
        .as_array()
        .unwrap()
        .iter()
        .find(|case| case["name"] == "user_valid")
        .unwrap();
    let user: User = read_message("conformance.v1.User", input["input"].clone());
    assert!(id.validate().is_ok());
    assert!(user.validate().is_ok());
    c.bench_function("validate_user_id", |b| {
        b.iter(|| black_box(&id).validate().unwrap())
    });
    c.bench_function("validate_user", |b| {
        b.iter(|| black_box(&user).validate().unwrap())
    });
}

criterion_group!(benches, validate);
criterion_main!(benches);
