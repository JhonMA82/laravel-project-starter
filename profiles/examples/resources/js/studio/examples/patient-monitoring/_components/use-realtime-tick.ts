import { useSyncExternalStore } from 'react';

import { createRealtimeTicker, MONITORING_SPEED } from './realtime-utils';

export const COMPACT_WAVEFORM_TICK_INTERVAL_MS = 100;
export const DETAIL_WAVEFORM_TICK_INTERVAL_MS = 100;

const getInitialTick = () => 0;
const monitoringSpeed = Math.max(MONITORING_SPEED, 0);
const compactWaveformTicker = createRealtimeTicker(COMPACT_WAVEFORM_TICK_INTERVAL_MS);
const detailWaveformTicker = createRealtimeTicker(DETAIL_WAVEFORM_TICK_INTERVAL_MS);
const trendTicker = createRealtimeTicker(1000);

function getTickSource(ticker: ReturnType<typeof createRealtimeTicker>) {
    return {
        subscribe: (listener: () => void) => ticker.subscribe(listener),
        getSnapshot: () => ticker.getSnapshot(),
    };
}

const compactSource = getTickSource(compactWaveformTicker);
const detailSource = getTickSource(detailWaveformTicker);
const trendSource = getTickSource(trendTicker);

export function useWaveformTick(compact: boolean) {
    const source = compact ? compactSource : detailSource;
    return useSyncExternalStore(source.subscribe, source.getSnapshot, getInitialTick) * monitoringSpeed;
}

export function useTrendTick() {
    return Math.floor(
        useSyncExternalStore(trendSource.subscribe, trendSource.getSnapshot, getInitialTick) * monitoringSpeed,
    );
}
