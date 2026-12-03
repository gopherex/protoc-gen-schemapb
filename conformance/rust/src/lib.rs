//! Consumer fixture: prost types and validators are generated before Cargo runs.

include!(concat!(env!("SCHEMAPB_PROST_OUT"), "/mod.rs"));
include!(concat!(env!("SCHEMAPB_PROST_OUT"), "/schemapb.rs"));

use std::sync::OnceLock;

use prost_reflect::{DescriptorPool, DynamicMessage};
use serde::de::IntoDeserializer;

pub fn descriptor_pool() -> &'static DescriptorPool {
    static POOL: OnceLock<DescriptorPool> = OnceLock::new();
    POOL.get_or_init(|| {
        DescriptorPool::decode(
            include_bytes!(concat!(env!("SCHEMAPB_PROST_OUT"), "/descriptors.binpb")).as_slice(),
        )
        .expect("read the conformance descriptor set")
    })
}

pub fn read_message<T: prost::Message + Default>(name: &str, input: serde_json::Value) -> T {
    let desc = descriptor_pool()
        .get_message_by_name(name)
        .expect("fixture type");
    DynamicMessage::deserialize(desc, input.into_deserializer())
        .expect("fixture ProtoJSON")
        .transcode_to()
        .expect("transcode fixture to the generated prost type")
}
