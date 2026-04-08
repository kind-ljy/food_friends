import React from 'react';
import {ActivityIndicator, View} from 'react-native';
import {NavigationContainer} from '@react-navigation/native';
import {createNativeStackNavigator} from '@react-navigation/native-stack';
import {createBottomTabNavigator} from '@react-navigation/bottom-tabs';
import {useAuth} from '../store/AuthContext';

import LoginScreen from '../screens/auth/LoginScreen';
import RegisterScreen from '../screens/auth/RegisterScreen';
import HomeScreen from '../screens/home/HomeScreen';
import PostDetailScreen from '../screens/post/PostDetailScreen';
import CreatePostScreen from '../screens/post/CreatePostScreen';
import ReviewScreen from '../screens/post/ReviewScreen';
import ProfileScreen from '../screens/profile/ProfileScreen';
import PreferencesScreen from '../screens/profile/PreferencesScreen';
import ChatScreen from '../screens/chat/ChatScreen';
import CalendarScreen from '../screens/calendar/CalendarScreen';
import CheckInMapScreen from '../screens/checkin/CheckInMapScreen';
import RecommendScreen from '../screens/recommend/RecommendScreen';
import NearbyScreen from '../screens/restaurant/NearbyScreen';

const AuthStack = createNativeStackNavigator();
const MainTab = createBottomTabNavigator();
const HomeStack = createNativeStackNavigator();
const DiscoverStack = createNativeStackNavigator();
const CalendarStack = createNativeStackNavigator();
const ProfileStack = createNativeStackNavigator();

const HomeStackNavigator = () => (
  <HomeStack.Navigator>
    <HomeStack.Screen name="PostList" component={HomeScreen} options={{title: '约饭广场'}} />
    <HomeStack.Screen name="PostDetail" component={PostDetailScreen} options={{title: '帖子详情'}} />
    <HomeStack.Screen name="CreatePost" component={CreatePostScreen} options={{title: '发布约饭'}} />
    <HomeStack.Screen name="Review" component={ReviewScreen} options={{title: '评价饭搭子'}} />
    <HomeStack.Screen name="Chat" component={ChatScreen} options={{title: '聊天'}} />
  </HomeStack.Navigator>
);

const DiscoverStackNavigator = () => (
  <DiscoverStack.Navigator>
    <DiscoverStack.Screen name="Recommend" component={RecommendScreen} options={{title: '今日推荐'}} />
    <DiscoverStack.Screen name="Nearby" component={NearbyScreen} options={{title: '附近餐厅'}} />
    <DiscoverStack.Screen name="CheckInMap" component={CheckInMapScreen} options={{title: '美食打卡'}} />
  </DiscoverStack.Navigator>
);

const CalendarStackNavigator = () => (
  <CalendarStack.Navigator>
    <CalendarStack.Screen name="CalendarMain" component={CalendarScreen} options={{title: '约饭日历'}} />
    <CalendarStack.Screen name="PostDetail" component={PostDetailScreen} options={{title: '帖子详情'}} />
  </CalendarStack.Navigator>
);

const ProfileStackNavigator = () => (
  <ProfileStack.Navigator>
    <ProfileStack.Screen name="ProfileMain" component={ProfileScreen} options={{title: '我的'}} />
    <ProfileStack.Screen name="Preferences" component={PreferencesScreen} options={{title: '口味偏好'}} />
  </ProfileStack.Navigator>
);

const MainTabNavigator = () => (
  <MainTab.Navigator screenOptions={{headerShown: false}}>
    <MainTab.Screen name="Home" component={HomeStackNavigator} options={{tabBarLabel: '约饭'}} />
    <MainTab.Screen name="Discover" component={DiscoverStackNavigator} options={{tabBarLabel: '发现'}} />
    <MainTab.Screen name="Calendar" component={CalendarStackNavigator} options={{tabBarLabel: '日历'}} />
    <MainTab.Screen name="Profile" component={ProfileStackNavigator} options={{tabBarLabel: '我的'}} />
  </MainTab.Navigator>
);

const AuthNavigator = () => (
  <AuthStack.Navigator screenOptions={{headerShown: false}}>
    <AuthStack.Screen name="Login" component={LoginScreen} />
    <AuthStack.Screen name="Register" component={RegisterScreen} />
  </AuthStack.Navigator>
);

const AppNavigator = () => {
  const {token, isLoading} = useAuth();

  if (isLoading) {
    return (
      <View style={{flex: 1, justifyContent: 'center', alignItems: 'center'}}>
        <ActivityIndicator size="large" color="#FF6B35" />
      </View>
    );
  }

  return (
    <NavigationContainer>
      {token ? <MainTabNavigator /> : <AuthNavigator />}
    </NavigationContainer>
  );
};

export default AppNavigator;
