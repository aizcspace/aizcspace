import { useQuery } from '@tanstack/react-query';
import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import { useState, useEffect } from 'react';
import {
  Calendar,
  Plus,
  Search,
  MapPin,
  Users,
  Star,
  Eye,
  Share2,
  Bookmark,
  CheckCircle,
  Calendar as CalendarIcon,
  Clock as ClockIcon
} from 'lucide-react';
import { Card, CardContent } from '../../../../components/ui/card';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { Input } from '../../../../components/ui/input';
import { Tabs, TabsList, TabsTrigger } from '../../../../components/ui/tabs';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../../../../components/ui/select';
import { useLanguage } from '../../../../context/LanguageContext';
import * as eventsApi from '../api/eventsApi';

export function EventsPage() {
  const { isZh } = useLanguage();
  const [activeTab, setActiveTab] = useState('upcoming');
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedType, setSelectedType] = useState('all');
  const [selectedLocation, setSelectedLocation] = useState('all');
  const [sortBy, setSortBy] = useState('date');

  const eventTypes = [
    { id: 'webinar', name: '网络研讨会', nameEn: 'Webinar', icon: '🎥', color: 'from-blue-500 to-cyan-500' },
    { id: 'workshop', name: '工作坊', nameEn: 'Workshop', icon: '🔧', color: 'from-green-500 to-emerald-500' },
    { id: 'meetup', name: '聚会', nameEn: 'Meetup', icon: '👥', color: 'from-purple-500 to-pink-500' },
    { id: 'conference', name: '会议', nameEn: 'Conference', icon: '🏛️', color: 'from-orange-500 to-red-500' },
    { id: 'hackathon', name: '黑客松', nameEn: 'Hackathon', icon: '💻', color: 'from-indigo-500 to-blue-500' },
    { id: 'demo', name: '演示', nameEn: 'Demo', icon: '🎯', color: 'from-yellow-500 to-orange-500' }
  ];

  const { data, isLoading: loading, error } = useQuery({
    queryKey: ['events', activeTab, sortBy, searchQuery, selectedType, selectedLocation],
    queryFn: () => eventsApi.getEvents({
      status: activeTab !== 'all' ? activeTab : undefined,
      type: selectedType !== 'all' ? selectedType : undefined,
      location: selectedLocation !== 'all' ? selectedLocation : undefined,
      sortBy,
      search: searchQuery || undefined
    })
  });

  const events = data?.events || [];
  const [localEvents, setEvents] = useState(events);
  useEffect(() => { setEvents(events); }, [events]);
  const displayEvents = localEvents.length > 0 || events.length === 0 ? localEvents : events;

  const formatDateTime = (dateString: string) => {
    const date = new Date(dateString);
    return date.toLocaleDateString('zh-CN', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    });
  };


  const getStatusColor = (status: string) => {
    switch (status) {
      case 'upcoming': return 'bg-blue-100 text-blue-800';
      case 'live': return 'bg-green-100 text-green-800';
      case 'ended': return 'bg-gray-100 text-gray-800';
      case 'cancelled': return 'bg-red-100 text-red-800';
      default: return 'bg-gray-100 text-gray-800';
    }
  };

  const getStatusText = (status: string) => {
    switch (status) {
      case 'upcoming': return isZh ? '即将开始' : 'Upcoming';
      case 'live': return isZh ? '进行中' : 'Live';
      case 'ended': return isZh ? '已结束' : 'Ended';
      case 'cancelled': return isZh ? '已取消' : 'Cancelled';
      default: return status;
    }
  };

  const getTypeInfo = (type: string) => {
    return eventTypes.find(t => t.id === type) || {
      id: type,
      name: type,
      nameEn: type,
      icon: '🎯',
      color: 'from-gray-500 to-gray-600'
    };
  };

  const getLocationText = (location: eventsApi.Event['location']) => {
    switch (location.type) {
      case 'online':
        return `${isZh ? '在线' : 'Online'} - ${location.platform}`;
      case 'offline':
        return `${isZh ? '线下' : 'Offline'} - ${location.address}`;
      case 'hybrid':
        return `${isZh ? '混合' : 'Hybrid'} - ${location.address}`;
      default:
        return location.type;
    }
  };

  const handleRegister = (eventId: string) => {
    setEvents(prev => prev.map(event => 
      event.id === eventId 
        ? { 
            ...event, 
            isRegistered: !event.isRegistered,
            capacity: {
              ...event.capacity,
              registered: event.isRegistered ? event.capacity.registered - 1 : event.capacity.registered + 1
            }
          }
        : event
    ));
  };

  const handleBookmark = (eventId: string) => {
    setEvents(prev => prev.map(event => 
      event.id === eventId 
        ? { ...event, isBookmarked: !event.isBookmarked }
        : event
    ));
  };

  
  if (error) {  return (
      <div className="flex items-center justify-center min-h-screen">
        <div className="text-center">
          <p className="text-red-500 text-lg mb-4">加载失败</p>
          <p className="text-gray-600">{error.message || '未知错误'}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <div className="w-full px-0 py-0">
        {/* 头部 */}
        <div className="bg-white border-b border-gray-200 px-6 py-4">
          <div className="flex items-center justify-between">
            <div>
              <h1 className="text-2xl font-semibold text-gray-900 flex items-center gap-2">
                <Calendar className="w-6 h-6" />
                {isZh ? '社区活动' : 'Community Events'}
              </h1>
              <p className="text-sm text-gray-600 mt-1">
                {isZh ? '参与线上活动，与社区互动' : 'Join online events and interact with the community'}
              </p>
            </div>
            <Button
              onClick={() => {}}
              className="bg-blue-600 hover:bg-blue-700"
            >
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '创建活动' : 'Create Event'}
            </Button>
          </div>
        </div>

        <div className="flex h-full">
          {/* 侧边栏 */}
          <div className="w-64 bg-white border-r border-gray-200 p-4">
            {/* 搜索 */}
            <Card className="mb-4">
              <CardContent className="p-4">
                <div className="relative">
                  <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400 w-4 h-4" />
                  <Input
                    placeholder={isZh ? '搜索活动...' : 'Search events...'}
                    value={searchQuery}
                    onChange={(e) => setSearchQuery(e.target.value)}
                    className="pl-10"
                  />
                </div>
              </CardContent>
            </Card>

            {/* 活动类型 */}
            <Card className="mb-4">
              <CardContent className="p-4">
                <h3 className="text-sm font-semibold text-gray-900 mb-3">{isZh ? '活动类型' : 'Event Type'}</h3>
                <Select value={selectedType} onValueChange={setSelectedType}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">{isZh ? '全部' : 'All'}</SelectItem>
                    {eventTypes.map((type) => (
                      <SelectItem key={type.id} value={type.id}>
                        {isZh ? type.name : type.nameEn}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </CardContent>
            </Card>

            {/* 地点类型 */}
            <Card className="mb-4">
              <CardContent className="p-4">
                <h3 className="text-sm font-semibold text-gray-900 mb-3">{isZh ? '地点类型' : 'Location Type'}</h3>
                <Select value={selectedLocation} onValueChange={setSelectedLocation}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">{isZh ? '全部' : 'All'}</SelectItem>
                    <SelectItem value="online">{isZh ? '在线' : 'Online'}</SelectItem>
                    <SelectItem value="offline">{isZh ? '线下' : 'Offline'}</SelectItem>
                    <SelectItem value="hybrid">{isZh ? '混合' : 'Hybrid'}</SelectItem>
                  </SelectContent>
                </Select>
              </CardContent>
            </Card>

            {/* 排序 */}
            <Card>
              <CardContent className="p-4">
                <h3 className="text-sm font-semibold text-gray-900 mb-3">{isZh ? '排序' : 'Sort By'}</h3>
                <div className="space-y-1">
                  {[
                    { value: 'date', label: isZh ? '时间' : 'Date' },
                    { value: 'popular', label: isZh ? '热度' : 'Popular' },
                    { value: 'views', label: isZh ? '浏览量' : 'Views' },
                    { value: 'capacity', label: isZh ? '参与人数' : 'Capacity' }
                  ].map((option) => (
                    <button
                      key={option.value}
                      onClick={() => setSortBy(option.value)}
                      className={`w-full text-left px-2 py-1.5 rounded text-sm transition-colors ${
                        sortBy === option.value
                          ? 'bg-blue-100 text-blue-700'
                          : 'hover:bg-gray-100'
                      }`}
                    >
                      {option.label}
                    </button>
                  ))}
                </div>
              </CardContent>
            </Card>
          </div>

          {/* 主内容区 */}
          <div className="flex-1 bg-gray-50 p-6">
            {/* 标签页 */}
            <Tabs value={activeTab} onValueChange={setActiveTab} className="mb-6">
              <TabsList className="grid w-full grid-cols-4">
                <TabsTrigger value="upcoming">
                  {isZh ? '即将开始' : 'Upcoming'} ({displayEvents.filter((e: any) => e.status === 'upcoming').length})
                </TabsTrigger>
                <TabsTrigger value="live">
                  {isZh ? '进行中' : 'Live'} ({displayEvents.filter((e: any) => e.status === 'live').length})
                </TabsTrigger>
                <TabsTrigger value="ended">
                  {isZh ? '已结束' : 'Ended'} ({displayEvents.filter((e: any) => e.status === 'ended').length})
                </TabsTrigger>
                <TabsTrigger value="all">
                  {isZh ? '全部' : 'All'} ({displayEvents.length})
                </TabsTrigger>
              </TabsList>
            </Tabs>

            {loading ? (
              <div className="text-center py-8">
                <div className="w-8 h-8 border-4 border-blue-200 border-t-blue-600 rounded-full animate-spin mx-auto mb-4"></div>
                <p className="text-gray-600">{isZh ? '加载中...' : 'Loading...'}</p>
              </div>
            ) : displayEvents.length === 0 ? (
              <div className="text-center py-8">
                <Calendar className="w-16 h-16 text-gray-400 mx-auto mb-4" />
                <h3 className="text-lg font-semibold text-gray-900 mb-2">
                  {isZh ? '暂无活动' : 'No events yet'}
                </h3>
                <p className="text-gray-600 mb-4">
                  {isZh ? '成为第一个创建活动的人' : 'Be the first to create an event'}
                </p>
                <Button onClick={() => {}}>
                  <Plus className="w-4 h-4 mr-2" />
                  {isZh ? '创建活动' : 'Create Event'}
                </Button>
              </div>
            ) : (
              <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
                {displayEvents.map((event: any) => {
                  const typeInfo = getTypeInfo(event.type);
                  return (
                    <Card key={event.id} className="hover:shadow-lg transition-shadow">
                      <CardContent className="p-0">
                        {/* 活动图片 */}
                        <div className="relative h-48 bg-gradient-to-r from-blue-500 to-purple-600 rounded-t-lg">
                          {event.imageUrl ? (
                            <img 
                              src={event.imageUrl} 
                              alt={event.title}
                              className="w-full h-full object-cover rounded-t-lg"
                            />
                          ) : (
                            <div className="flex items-center justify-center h-full">
                              <CalendarIcon className="w-16 h-16 text-white opacity-50" />
                            </div>
                          )}
                          <div className="absolute top-4 right-4 flex space-x-2">
                            <Badge className={getStatusColor(event.status)}>
                              {getStatusText(event.status)}
                            </Badge>
                            <Badge className={`bg-gradient-to-r ${typeInfo.color} text-white`}>
                              {isZh ? typeInfo.name : typeInfo.nameEn}
                            </Badge>
                          </div>
                        </div>

                        <div className="p-6">
                          {/* 活动信息 */}
                          <div className="mb-4">
                            <h3 className="text-xl font-semibold text-gray-900 mb-2 line-clamp-2">
                              {event.title}
                            </h3>
                            <p className="text-gray-600 text-sm line-clamp-3 mb-3">
                              {event.description}
                            </p>
                          </div>

                          {/* 组织者信息 */}
                          <div className="flex items-center space-x-2 mb-4">
                            <div className="w-8 h-8 bg-gradient-to-r from-green-500 to-blue-500 rounded-full flex items-center justify-center text-white font-semibold text-sm">
                              {event.organizer.name.charAt(0)}
                            </div>
                            <div>
                              <div className="flex items-center space-x-1">
                                <span className="font-medium text-gray-900 text-sm">{event.organizer.name}</span>
                                {event.organizer.isVerified && (
                                  <CheckCircle className="w-3 h-3 text-blue-500" />
                                )}
                              </div>
                              <p className="text-xs text-gray-500">{isZh ? '组织者' : 'Organizer'}</p>
                            </div>
                          </div>

                          {/* 时间地点信息 */}
                          <div className="space-y-2 mb-4">
                            <div className="flex items-center text-sm text-gray-600">
                              <ClockIcon className="w-4 h-4 mr-2" />
                              {formatDateTime(event.dateTime.start)}
                            </div>
                            <div className="flex items-center text-sm text-gray-600">
                              <MapPin className="w-4 h-4 mr-2" />
                              {getLocationText(event.location)}
                            </div>
                            <div className="flex items-center text-sm text-gray-600">
                              <Users className="w-4 h-4 mr-2" />
                              {event.capacity.registered}/{event.capacity.max} {isZh ? '人参与' : 'participants'}
                              {event.capacity.waiting > 0 && (
                                <span className="ml-2 text-orange-600">
                                  ({event.capacity.waiting} {isZh ? '人等待' : 'waiting'})
                                </span>
                              )}
                            </div>
                          </div>

                          {/* 标签 */}
                          <div className="flex flex-wrap gap-2 mb-4">
                            {event.tags.map((tag) => (
                              <Badge key={tag} variant="outline" className="text-xs">
                                {tag}
                              </Badge>
                            ))}
                          </div>

                          {/* 操作按钮 */}
                          <div className="flex items-center justify-between">
                            <div className="flex items-center space-x-4 text-sm text-gray-500">
                              <div className="flex items-center">
                                <Eye className="w-4 h-4 mr-1" />
                                {event.views}
                              </div>
                              <div className="flex items-center">
                                <Star className="w-4 h-4 mr-1" />
                                {event.likes}
                              </div>
                            </div>
                            <div className="flex items-center space-x-2">
                              <Button
                                variant="ghost"
                                size="sm"
                                onClick={() => handleBookmark(event.id)}
                                className={event.isBookmarked ? 'text-blue-500' : ''}
                              >
                                <Bookmark className={`w-4 h-4 ${event.isBookmarked ? 'fill-current' : ''}`} />
                              </Button>
                              <Button variant="ghost" size="sm">
                                <Share2 className="w-4 h-4" />
                              </Button>
                              <Button
                                onClick={() => handleRegister(event.id)}
                                variant={event.isRegistered ? 'outline' : 'default'}
                                size="sm"
                                disabled={event.status === 'ended' || event.status === 'cancelled'}
                              >
                                {event.isRegistered 
                                  ? (isZh ? '已报名' : 'Registered')
                                  : (isZh ? '报名' : 'Register')
                                }
                              </Button>
                            </div>
                          </div>
                        </div>
                      </CardContent>
                    </Card>
                  );
                })}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
