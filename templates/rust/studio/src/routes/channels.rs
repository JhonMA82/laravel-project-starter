use laravel::broadcast::Channels;

pub fn routes(channel: &mut Channels) {
    crate::starter::notifications::channels(channel);
}
