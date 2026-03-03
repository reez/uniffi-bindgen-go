/* This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at http://mozilla.org/MPL/2.0/. */

use std::collections::HashMap;

#[derive(Debug, Clone, Eq, PartialEq, Hash)]
pub struct KeyWithBytes {
    pub key: Vec<u8>,
}

fn echo_record_key_map(input: HashMap<KeyWithBytes, String>) -> HashMap<KeyWithBytes, String> {
    input
}

fn echo_sequence_key_map(input: HashMap<Vec<u32>, String>) -> HashMap<Vec<u32>, String> {
    input
}

include!(concat!(env!("OUT_DIR"), "/issue88.uniffi.rs"));
