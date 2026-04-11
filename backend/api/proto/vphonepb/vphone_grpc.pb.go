// Code generated manually for VPhone service

package vphonepb

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

// This is a compile-time assertion to ensure that this generated file
// is compatible with the grpc package it is being compiled against.
const _ = grpc.SupportPackageIsVersion7

// VPhoneServiceClient is the client API for VPhoneService service.
type VPhoneServiceClient interface {
	// Device Management
	CreateDevice(ctx context.Context, in *CreateDeviceRequest, opts ...grpc.CallOption) (*Device, error)
	GetDevice(ctx context.Context, in *GetDeviceRequest, opts ...grpc.CallOption) (*Device, error)
	ListDevices(ctx context.Context, in *ListDevicesRequest, opts ...grpc.CallOption) (*ListDevicesResponse, error)
	UpdateDevice(ctx context.Context, in *UpdateDeviceRequest, opts ...grpc.CallOption) (*Device, error)
	DeleteDevice(ctx context.Context, in *DeleteDeviceRequest, opts ...grpc.CallOption) (*emptypb.Empty, error)
	UpdateDeviceStatus(ctx context.Context, in *UpdateDeviceStatusRequest, opts ...grpc.CallOption) (*Device, error)

	// Task Management
	CreateTask(ctx context.Context, in *CreateTaskRequest, opts ...grpc.CallOption) (*Task, error)
	GetTask(ctx context.Context, in *GetTaskRequest, opts ...grpc.CallOption) (*Task, error)
	ListTasks(ctx context.Context, in *ListTasksRequest, opts ...grpc.CallOption) (*ListTasksResponse, error)
	CancelTask(ctx context.Context, in *CancelTaskRequest, opts ...grpc.CallOption) (*Task, error)
	GetQueueStatus(ctx context.Context, in *GetQueueStatusRequest, opts ...grpc.CallOption) (*QueueStatus, error)

	// Screen Streaming
	StreamScreen(ctx context.Context, in *StreamScreenRequest, opts ...grpc.CallOption) (VPhoneService_StreamScreenClient, error)
	SendInput(ctx context.Context, in *SendInputRequest, opts ...grpc.CallOption) (*emptypb.Empty, error)

	// Workbench Management
	GetDeviceWorkbenches(ctx context.Context, in *GetDeviceWorkbenchesRequest, opts ...grpc.CallOption) (*WorkbenchesResponse, error)
	UpdateDeviceWorkbenches(ctx context.Context, in *UpdateDeviceWorkbenchesRequest, opts ...grpc.CallOption) (*Device, error)

	// Event Streaming
	SubscribeEvents(ctx context.Context, in *SubscribeEventsRequest, opts ...grpc.CallOption) (VPhoneService_SubscribeEventsClient, error)
}

type vPhoneServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewVPhoneServiceClient(cc grpc.ClientConnInterface) VPhoneServiceClient {
	return &vPhoneServiceClient{cc}
}

func (c *vPhoneServiceClient) CreateDevice(ctx context.Context, in *CreateDeviceRequest, opts ...grpc.CallOption) (*Device, error) {
	out := new(Device)
	err := c.cc.Invoke(ctx, "/vphone.VPhoneService/CreateDevice", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *vPhoneServiceClient) GetDevice(ctx context.Context, in *GetDeviceRequest, opts ...grpc.CallOption) (*Device, error) {
	out := new(Device)
	err := c.cc.Invoke(ctx, "/vphone.VPhoneService/GetDevice", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *vPhoneServiceClient) ListDevices(ctx context.Context, in *ListDevicesRequest, opts ...grpc.CallOption) (*ListDevicesResponse, error) {
	out := new(ListDevicesResponse)
	err := c.cc.Invoke(ctx, "/vphone.VPhoneService/ListDevices", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *vPhoneServiceClient) UpdateDevice(ctx context.Context, in *UpdateDeviceRequest, opts ...grpc.CallOption) (*Device, error) {
	out := new(Device)
	err := c.cc.Invoke(ctx, "/vphone.VPhoneService/UpdateDevice", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *vPhoneServiceClient) DeleteDevice(ctx context.Context, in *DeleteDeviceRequest, opts ...grpc.CallOption) (*emptypb.Empty, error) {
	out := new(emptypb.Empty)
	err := c.cc.Invoke(ctx, "/vphone.VPhoneService/DeleteDevice", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *vPhoneServiceClient) UpdateDeviceStatus(ctx context.Context, in *UpdateDeviceStatusRequest, opts ...grpc.CallOption) (*Device, error) {
	out := new(Device)
	err := c.cc.Invoke(ctx, "/vphone.VPhoneService/UpdateDeviceStatus", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *vPhoneServiceClient) CreateTask(ctx context.Context, in *CreateTaskRequest, opts ...grpc.CallOption) (*Task, error) {
	out := new(Task)
	err := c.cc.Invoke(ctx, "/vphone.VPhoneService/CreateTask", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *vPhoneServiceClient) GetTask(ctx context.Context, in *GetTaskRequest, opts ...grpc.CallOption) (*Task, error) {
	out := new(Task)
	err := c.cc.Invoke(ctx, "/vphone.VPhoneService/GetTask", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *vPhoneServiceClient) ListTasks(ctx context.Context, in *ListTasksRequest, opts ...grpc.CallOption) (*ListTasksResponse, error) {
	out := new(ListTasksResponse)
	err := c.cc.Invoke(ctx, "/vphone.VPhoneService/ListTasks", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *vPhoneServiceClient) CancelTask(ctx context.Context, in *CancelTaskRequest, opts ...grpc.CallOption) (*Task, error) {
	out := new(Task)
	err := c.cc.Invoke(ctx, "/vphone.VPhoneService/CancelTask", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *vPhoneServiceClient) GetQueueStatus(ctx context.Context, in *GetQueueStatusRequest, opts ...grpc.CallOption) (*QueueStatus, error) {
	out := new(QueueStatus)
	err := c.cc.Invoke(ctx, "/vphone.VPhoneService/GetQueueStatus", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *vPhoneServiceClient) StreamScreen(ctx context.Context, in *StreamScreenRequest, opts ...grpc.CallOption) (VPhoneService_StreamScreenClient, error) {
	stream, err := c.cc.NewStream(ctx, &VPhoneService_ServiceDesc.Streams[0], "/vphone.VPhoneService/StreamScreen", opts...)
	if err != nil {
		return nil, err
	}
	x := &vPhoneServiceStreamScreenClient{stream}
	if err := x.ClientStream.SendMsg(in); err != nil {
		return nil, err
	}
	if err := x.ClientStream.CloseSend(); err != nil {
		return nil, err
	}
	return x, nil
}

type VPhoneService_StreamScreenClient interface {
	Recv() (*ScreenFrame, error)
	grpc.ClientStream
}

type vPhoneServiceStreamScreenClient struct {
	grpc.ClientStream
}

func (x *vPhoneServiceStreamScreenClient) Recv() (*ScreenFrame, error) {
	m := new(ScreenFrame)
	if err := x.ClientStream.RecvMsg(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (c *vPhoneServiceClient) SendInput(ctx context.Context, in *SendInputRequest, opts ...grpc.CallOption) (*emptypb.Empty, error) {
	out := new(emptypb.Empty)
	err := c.cc.Invoke(ctx, "/vphone.VPhoneService/SendInput", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *vPhoneServiceClient) GetDeviceWorkbenches(ctx context.Context, in *GetDeviceWorkbenchesRequest, opts ...grpc.CallOption) (*WorkbenchesResponse, error) {
	out := new(WorkbenchesResponse)
	err := c.cc.Invoke(ctx, "/vphone.VPhoneService/GetDeviceWorkbenches", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *vPhoneServiceClient) UpdateDeviceWorkbenches(ctx context.Context, in *UpdateDeviceWorkbenchesRequest, opts ...grpc.CallOption) (*Device, error) {
	out := new(Device)
	err := c.cc.Invoke(ctx, "/vphone.VPhoneService/UpdateDeviceWorkbenches", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *vPhoneServiceClient) SubscribeEvents(ctx context.Context, in *SubscribeEventsRequest, opts ...grpc.CallOption) (VPhoneService_SubscribeEventsClient, error) {
	stream, err := c.cc.NewStream(ctx, &VPhoneService_ServiceDesc.Streams[1], "/vphone.VPhoneService/SubscribeEvents", opts...)
	if err != nil {
		return nil, err
	}
	x := &vPhoneServiceSubscribeEventsClient{stream}
	if err := x.ClientStream.SendMsg(in); err != nil {
		return nil, err
	}
	if err := x.ClientStream.CloseSend(); err != nil {
		return nil, err
	}
	return x, nil
}

type VPhoneService_SubscribeEventsClient interface {
	Recv() (*VPhoneEvent, error)
	grpc.ClientStream
}

type vPhoneServiceSubscribeEventsClient struct {
	grpc.ClientStream
}

func (x *vPhoneServiceSubscribeEventsClient) Recv() (*VPhoneEvent, error) {
	m := new(VPhoneEvent)
	if err := x.ClientStream.RecvMsg(m); err != nil {
		return nil, err
	}
	return m, nil
}

// VPhoneServiceServer is the server API for VPhoneService service.
type VPhoneServiceServer interface {
	// Device Management
	CreateDevice(context.Context, *CreateDeviceRequest) (*Device, error)
	GetDevice(context.Context, *GetDeviceRequest) (*Device, error)
	ListDevices(context.Context, *ListDevicesRequest) (*ListDevicesResponse, error)
	UpdateDevice(context.Context, *UpdateDeviceRequest) (*Device, error)
	DeleteDevice(context.Context, *DeleteDeviceRequest) (*emptypb.Empty, error)
	UpdateDeviceStatus(context.Context, *UpdateDeviceStatusRequest) (*Device, error)

	// Task Management
	CreateTask(context.Context, *CreateTaskRequest) (*Task, error)
	GetTask(context.Context, *GetTaskRequest) (*Task, error)
	ListTasks(context.Context, *ListTasksRequest) (*ListTasksResponse, error)
	CancelTask(context.Context, *CancelTaskRequest) (*Task, error)
	GetQueueStatus(context.Context, *GetQueueStatusRequest) (*QueueStatus, error)

	// Screen Streaming
	StreamScreen(*StreamScreenRequest, VPhoneService_StreamScreenServer) error
	SendInput(context.Context, *SendInputRequest) (*emptypb.Empty, error)

	// Workbench Management
	GetDeviceWorkbenches(context.Context, *GetDeviceWorkbenchesRequest) (*WorkbenchesResponse, error)
	UpdateDeviceWorkbenches(context.Context, *UpdateDeviceWorkbenchesRequest) (*Device, error)

	// Event Streaming
	SubscribeEvents(*SubscribeEventsRequest, VPhoneService_SubscribeEventsServer) error
}

// UnimplementedVPhoneServiceServer must be embedded to have forward compatible implementations.
type UnimplementedVPhoneServiceServer struct {
}

func (UnimplementedVPhoneServiceServer) CreateDevice(context.Context, *CreateDeviceRequest) (*Device, error) {
	return nil, status.Errorf(codes.Unimplemented, "method CreateDevice not implemented")
}

func (UnimplementedVPhoneServiceServer) GetDevice(context.Context, *GetDeviceRequest) (*Device, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetDevice not implemented")
}

func (UnimplementedVPhoneServiceServer) ListDevices(context.Context, *ListDevicesRequest) (*ListDevicesResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ListDevices not implemented")
}

func (UnimplementedVPhoneServiceServer) UpdateDevice(context.Context, *UpdateDeviceRequest) (*Device, error) {
	return nil, status.Errorf(codes.Unimplemented, "method UpdateDevice not implemented")
}

func (UnimplementedVPhoneServiceServer) DeleteDevice(context.Context, *DeleteDeviceRequest) (*emptypb.Empty, error) {
	return nil, status.Errorf(codes.Unimplemented, "method DeleteDevice not implemented")
}

func (UnimplementedVPhoneServiceServer) UpdateDeviceStatus(context.Context, *UpdateDeviceStatusRequest) (*Device, error) {
	return nil, status.Errorf(codes.Unimplemented, "method UpdateDeviceStatus not implemented")
}

func (UnimplementedVPhoneServiceServer) CreateTask(context.Context, *CreateTaskRequest) (*Task, error) {
	return nil, status.Errorf(codes.Unimplemented, "method CreateTask not implemented")
}

func (UnimplementedVPhoneServiceServer) GetTask(context.Context, *GetTaskRequest) (*Task, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetTask not implemented")
}

func (UnimplementedVPhoneServiceServer) ListTasks(context.Context, *ListTasksRequest) (*ListTasksResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ListTasks not implemented")
}

func (UnimplementedVPhoneServiceServer) CancelTask(context.Context, *CancelTaskRequest) (*Task, error) {
	return nil, status.Errorf(codes.Unimplemented, "method CancelTask not implemented")
}

func (UnimplementedVPhoneServiceServer) GetQueueStatus(context.Context, *GetQueueStatusRequest) (*QueueStatus, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetQueueStatus not implemented")
}

func (UnimplementedVPhoneServiceServer) StreamScreen(*StreamScreenRequest, VPhoneService_StreamScreenServer) error {
	return status.Errorf(codes.Unimplemented, "method StreamScreen not implemented")
}

func (UnimplementedVPhoneServiceServer) SendInput(context.Context, *SendInputRequest) (*emptypb.Empty, error) {
	return nil, status.Errorf(codes.Unimplemented, "method SendInput not implemented")
}

func (UnimplementedVPhoneServiceServer) GetDeviceWorkbenches(context.Context, *GetDeviceWorkbenchesRequest) (*WorkbenchesResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetDeviceWorkbenches not implemented")
}

func (UnimplementedVPhoneServiceServer) UpdateDeviceWorkbenches(context.Context, *UpdateDeviceWorkbenchesRequest) (*Device, error) {
	return nil, status.Errorf(codes.Unimplemented, "method UpdateDeviceWorkbenches not implemented")
}

func (UnimplementedVPhoneServiceServer) SubscribeEvents(*SubscribeEventsRequest, VPhoneService_SubscribeEventsServer) error {
	return status.Errorf(codes.Unimplemented, "method SubscribeEvents not implemented")
}

// UnsafeVPhoneServiceServer may be embedded to opt out of forward compatibility for this service.
type UnsafeVPhoneServiceServer interface {
	mustEmbedUnimplementedVPhoneServiceServer()
}

func RegisterVPhoneServiceServer(s grpc.ServiceRegistrar, srv VPhoneServiceServer) {
	s.RegisterService(&VPhoneService_ServiceDesc, srv)
}

func _VPhoneService_CreateDevice_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CreateDeviceRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(VPhoneServiceServer).CreateDevice(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/vphone.VPhoneService/CreateDevice",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(VPhoneServiceServer).CreateDevice(ctx, req.(*CreateDeviceRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _VPhoneService_GetDevice_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetDeviceRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(VPhoneServiceServer).GetDevice(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/vphone.VPhoneService/GetDevice",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(VPhoneServiceServer).GetDevice(ctx, req.(*GetDeviceRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _VPhoneService_ListDevices_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ListDevicesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(VPhoneServiceServer).ListDevices(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/vphone.VPhoneService/ListDevices",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(VPhoneServiceServer).ListDevices(ctx, req.(*ListDevicesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _VPhoneService_UpdateDevice_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(UpdateDeviceRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(VPhoneServiceServer).UpdateDevice(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/vphone.VPhoneService/UpdateDevice",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(VPhoneServiceServer).UpdateDevice(ctx, req.(*UpdateDeviceRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _VPhoneService_DeleteDevice_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DeleteDeviceRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(VPhoneServiceServer).DeleteDevice(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/vphone.VPhoneService/DeleteDevice",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(VPhoneServiceServer).DeleteDevice(ctx, req.(*DeleteDeviceRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _VPhoneService_UpdateDeviceStatus_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(UpdateDeviceStatusRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(VPhoneServiceServer).UpdateDeviceStatus(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/vphone.VPhoneService/UpdateDeviceStatus",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(VPhoneServiceServer).UpdateDeviceStatus(ctx, req.(*UpdateDeviceStatusRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _VPhoneService_CreateTask_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CreateTaskRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(VPhoneServiceServer).CreateTask(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/vphone.VPhoneService/CreateTask",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(VPhoneServiceServer).CreateTask(ctx, req.(*CreateTaskRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _VPhoneService_GetTask_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetTaskRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(VPhoneServiceServer).GetTask(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/vphone.VPhoneService/GetTask",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(VPhoneServiceServer).GetTask(ctx, req.(*GetTaskRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _VPhoneService_ListTasks_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ListTasksRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(VPhoneServiceServer).ListTasks(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/vphone.VPhoneService/ListTasks",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(VPhoneServiceServer).ListTasks(ctx, req.(*ListTasksRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _VPhoneService_CancelTask_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CancelTaskRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(VPhoneServiceServer).CancelTask(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/vphone.VPhoneService/CancelTask",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(VPhoneServiceServer).CancelTask(ctx, req.(*CancelTaskRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _VPhoneService_GetQueueStatus_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetQueueStatusRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(VPhoneServiceServer).GetQueueStatus(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/vphone.VPhoneService/GetQueueStatus",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(VPhoneServiceServer).GetQueueStatus(ctx, req.(*GetQueueStatusRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _VPhoneService_StreamScreen_Handler(srv interface{}, stream grpc.ServerStream) error {
	m := new(StreamScreenRequest)
	if err := stream.RecvMsg(m); err != nil {
		return err
	}
	return srv.(VPhoneServiceServer).StreamScreen(m, &vPhoneServiceStreamScreenServer{stream})
}

type VPhoneService_StreamScreenServer interface {
	Send(*ScreenFrame) error
	grpc.ServerStream
}

type vPhoneServiceStreamScreenServer struct {
	grpc.ServerStream
}

func (x *vPhoneServiceStreamScreenServer) Send(m *ScreenFrame) error {
	return x.ServerStream.SendMsg(m)
}

func _VPhoneService_SendInput_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SendInputRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(VPhoneServiceServer).SendInput(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/vphone.VPhoneService/SendInput",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(VPhoneServiceServer).SendInput(ctx, req.(*SendInputRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _VPhoneService_GetDeviceWorkbenches_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetDeviceWorkbenchesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(VPhoneServiceServer).GetDeviceWorkbenches(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/vphone.VPhoneService/GetDeviceWorkbenches",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(VPhoneServiceServer).GetDeviceWorkbenches(ctx, req.(*GetDeviceWorkbenchesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _VPhoneService_UpdateDeviceWorkbenches_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(UpdateDeviceWorkbenchesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(VPhoneServiceServer).UpdateDeviceWorkbenches(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/vphone.VPhoneService/UpdateDeviceWorkbenches",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(VPhoneServiceServer).UpdateDeviceWorkbenches(ctx, req.(*UpdateDeviceWorkbenchesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _VPhoneService_SubscribeEvents_Handler(srv interface{}, stream grpc.ServerStream) error {
	m := new(SubscribeEventsRequest)
	if err := stream.RecvMsg(m); err != nil {
		return err
	}
	return srv.(VPhoneServiceServer).SubscribeEvents(m, &vPhoneServiceSubscribeEventsServer{stream})
}

type VPhoneService_SubscribeEventsServer interface {
	Send(*VPhoneEvent) error
	grpc.ServerStream
}

type vPhoneServiceSubscribeEventsServer struct {
	grpc.ServerStream
}

func (x *vPhoneServiceSubscribeEventsServer) Send(m *VPhoneEvent) error {
	return x.ServerStream.SendMsg(m)
}

// VPhoneService_ServiceDesc is the grpc.ServiceDesc for VPhoneService service.
var VPhoneService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "vphone.VPhoneService",
	HandlerType: (*VPhoneServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "CreateDevice",
			Handler:    _VPhoneService_CreateDevice_Handler,
		},
		{
			MethodName: "GetDevice",
			Handler:    _VPhoneService_GetDevice_Handler,
		},
		{
			MethodName: "ListDevices",
			Handler:    _VPhoneService_ListDevices_Handler,
		},
		{
			MethodName: "UpdateDevice",
			Handler:    _VPhoneService_UpdateDevice_Handler,
		},
		{
			MethodName: "DeleteDevice",
			Handler:    _VPhoneService_DeleteDevice_Handler,
		},
		{
			MethodName: "UpdateDeviceStatus",
			Handler:    _VPhoneService_UpdateDeviceStatus_Handler,
		},
		{
			MethodName: "CreateTask",
			Handler:    _VPhoneService_CreateTask_Handler,
		},
		{
			MethodName: "GetTask",
			Handler:    _VPhoneService_GetTask_Handler,
		},
		{
			MethodName: "ListTasks",
			Handler:    _VPhoneService_ListTasks_Handler,
		},
		{
			MethodName: "CancelTask",
			Handler:    _VPhoneService_CancelTask_Handler,
		},
		{
			MethodName: "GetQueueStatus",
			Handler:    _VPhoneService_GetQueueStatus_Handler,
		},
		{
			MethodName: "SendInput",
			Handler:    _VPhoneService_SendInput_Handler,
		},
		{
			MethodName: "GetDeviceWorkbenches",
			Handler:    _VPhoneService_GetDeviceWorkbenches_Handler,
		},
		{
			MethodName: "UpdateDeviceWorkbenches",
			Handler:    _VPhoneService_UpdateDeviceWorkbenches_Handler,
		},
	},
	Streams: []grpc.StreamDesc{
		{
			StreamName:    "StreamScreen",
			Handler:       _VPhoneService_StreamScreen_Handler,
			ServerStreams: true,
		},
		{
			StreamName:    "SubscribeEvents",
			Handler:       _VPhoneService_SubscribeEvents_Handler,
			ServerStreams: true,
		},
	},
	Metadata: "vphone.proto",
}
