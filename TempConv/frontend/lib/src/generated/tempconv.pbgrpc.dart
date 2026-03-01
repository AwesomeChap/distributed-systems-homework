// Generated code - do not modify by hand.
// Regenerate with: protoc --dart_out=grpc:lib/src/generated -Iproto proto/tempconv.proto

import 'dart:core' as $core;
import 'package:grpc/service_api.dart' as $grpc;
import 'tempconv.pb.dart' as $0;

class TempConvServiceClient extends $grpc.Client {
  static final _$celsiusToFahrenheit =
      $grpc.ClientMethod<$0.TempRequest, $0.TempResponse>(
    '/tempconv.TempConvService/CelsiusToFahrenheit',
    ($0.TempRequest value) => value.writeToBuffer(),
    ($core.List<$core.int> value) => $0.TempResponse.fromBuffer(value),
  );
  static final _$fahrenheitToCelsius =
      $grpc.ClientMethod<$0.TempRequest, $0.TempResponse>(
    '/tempconv.TempConvService/FahrenheitToCelsius',
    ($0.TempRequest value) => value.writeToBuffer(),
    ($core.List<$core.int> value) => $0.TempResponse.fromBuffer(value),
  );

  TempConvServiceClient($grpc.ClientChannel channel,
      {$grpc.CallOptions? options,
      $core.Iterable<$grpc.ClientInterceptor>? interceptors})
      : super(channel, options: options, interceptors: interceptors);

  $grpc.ResponseFuture<$0.TempResponse> celsiusToFahrenheit(
      $0.TempRequest request,
      {$grpc.CallOptions? options}) {
    return $createUnaryCall(_$celsiusToFahrenheit, request, options: options);
  }

  $grpc.ResponseFuture<$0.TempResponse> fahrenheitToCelsius(
      $0.TempRequest request,
      {$grpc.CallOptions? options}) {
    return $createUnaryCall(_$fahrenheitToCelsius, request, options: options);
  }
}
