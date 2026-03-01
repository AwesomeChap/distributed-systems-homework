// Generated code - do not modify by hand.
// Regenerate with: protoc --dart_out=grpc:lib/src/generated -Iproto proto/tempconv.proto

import 'dart:core' as $core;
import 'package:protobuf/protobuf.dart' as $pb;

class TempRequest extends $pb.GeneratedMessage {
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
    const $core.bool.fromEnvironment('protobuf.omit_message_names')
        ? ''
        : 'TempRequest',
    package: const $pb.PackageName(
      const $core.bool.fromEnvironment('protobuf.omit_message_names')
          ? ''
          : 'tempconv',
    ),
    createEmptyInstance: create,
  )..a<$core.double>(
      1,
      const $core.bool.fromEnvironment('protobuf.omit_field_names')
          ? ''
          : 'value',
      $pb.PbFieldType.OD,
    );

  TempRequest._() : super();

  factory TempRequest({$core.double? value}) {
    final result = create();
    if (value != null) result.value = value;
    return result;
  }

  factory TempRequest.fromBuffer($core.List<$core.int> i,
          [$pb.ExtensionRegistry r = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(i, r);

  factory TempRequest.fromJson($core.String i,
          [$pb.ExtensionRegistry r = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(i, r);

  static TempRequest create() => TempRequest._();
  static $pb.PbList<TempRequest> createRepeated() =>
      $pb.PbList<TempRequest>();

  @$core.override
  TempRequest createEmptyInstance() => create();

  static TempRequest? _defaultInstance;
  static TempRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<TempRequest>(create);

  @$core.override
  TempRequest clone() => TempRequest()..mergeFromMessage(this);

  @$pb.TagNumber(1)
  $core.double get value => $_getN(0);
  @$pb.TagNumber(1)
  set value($core.double v) {
    $_setDouble(0, v);
  }

  @$pb.TagNumber(1)
  $core.bool hasValue() => $_has(0);
  @$pb.TagNumber(1)
  void clearValue() => clearField(1);

  @$core.override
  $pb.BuilderInfo get info_ => _i;
}

class TempResponse extends $pb.GeneratedMessage {
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
    const $core.bool.fromEnvironment('protobuf.omit_message_names')
        ? ''
        : 'TempResponse',
    package: const $pb.PackageName(
      const $core.bool.fromEnvironment('protobuf.omit_message_names')
          ? ''
          : 'tempconv',
    ),
    createEmptyInstance: create,
  )
    ..a<$core.double>(
      1,
      const $core.bool.fromEnvironment('protobuf.omit_field_names')
          ? ''
          : 'input',
      $pb.PbFieldType.OD,
    )
    ..a<$core.double>(
      2,
      const $core.bool.fromEnvironment('protobuf.omit_field_names')
          ? ''
          : 'output',
      $pb.PbFieldType.OD,
    );

  TempResponse._() : super();

  factory TempResponse({$core.double? input, $core.double? output}) {
    final result = create();
    if (input != null) result.input = input;
    if (output != null) result.output = output;
    return result;
  }

  factory TempResponse.fromBuffer($core.List<$core.int> i,
          [$pb.ExtensionRegistry r = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(i, r);

  factory TempResponse.fromJson($core.String i,
          [$pb.ExtensionRegistry r = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(i, r);

  static TempResponse create() => TempResponse._();
  static $pb.PbList<TempResponse> createRepeated() =>
      $pb.PbList<TempResponse>();

  @$core.override
  TempResponse createEmptyInstance() => create();

  static TempResponse? _defaultInstance;
  static TempResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<TempResponse>(create);

  @$core.override
  TempResponse clone() => TempResponse()..mergeFromMessage(this);

  @$pb.TagNumber(1)
  $core.double get input => $_getN(0);
  @$pb.TagNumber(1)
  set input($core.double v) {
    $_setDouble(0, v);
  }

  @$pb.TagNumber(1)
  $core.bool hasInput() => $_has(0);
  @$pb.TagNumber(1)
  void clearInput() => clearField(1);

  @$pb.TagNumber(2)
  $core.double get output => $_getN(1);
  @$pb.TagNumber(2)
  set output($core.double v) {
    $_setDouble(1, v);
  }

  @$pb.TagNumber(2)
  $core.bool hasOutput() => $_has(1);
  @$pb.TagNumber(2)
  void clearOutput() => clearField(2);

  @$core.override
  $pb.BuilderInfo get info_ => _i;
}
