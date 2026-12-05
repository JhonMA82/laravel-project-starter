// This index is maintained by the native starter generators.
use laravel::prelude::Router;

use crate::starter::resources::Resource;

static RESOURCES: &[&Resource] = &[];

pub fn resources() -> &'static [&'static Resource] {
    RESOURCES
}

pub fn routes(_router: &mut Router) {}
