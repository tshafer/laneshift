export declare function requestHeaders(
  headers: Record<string, string | string[] | undefined>
): { 'x-laneshift-request-id': string; 'traceparent': string }
