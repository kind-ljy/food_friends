import React, {useState, useEffect} from 'react';
import {View, Text, ScrollView, TouchableOpacity, StyleSheet} from 'react-native';
import {Post} from '../../types';
import * as api from '../../api';

const CalendarScreen = ({navigation}: any) => {
  const [posts, setPosts] = useState<Post[]>([]);
  const [selectedDate, setSelectedDate] = useState(new Date());

  useEffect(() => {
    loadPosts();
  }, []);

  const loadPosts = async () => {
    try {
      const [mine, joined] = await Promise.all([api.getMyPosts(), api.getJoinedPosts()]);
      const allPosts = [...(mine.data || []), ...(joined.data || [])];
      setPosts(allPosts);
    } catch {}
  };

  const getDaysInMonth = (year: number, month: number) => new Date(year, month + 1, 0).getDate();
  const getFirstDayOfWeek = (year: number, month: number) => new Date(year, month, 1).getDay();

  const year = selectedDate.getFullYear();
  const month = selectedDate.getMonth();
  const daysInMonth = getDaysInMonth(year, month);
  const firstDay = getFirstDayOfWeek(year, month);

  const postDates = new Map<string, Post[]>();
  posts.forEach(p => {
    const d = new Date(p.dining_time);
    const key = `${d.getFullYear()}-${d.getMonth()}-${d.getDate()}`;
    if (!postDates.has(key)) postDates.set(key, []);
    postDates.get(key)!.push(p);
  });

  const today = new Date();
  const todayKey = `${today.getFullYear()}-${today.getMonth()}-${today.getDate()}`;

  const prevMonth = () => setSelectedDate(new Date(year, month - 1, 1));
  const nextMonth = () => setSelectedDate(new Date(year, month + 1, 1));

  const weekDays = ['日', '一', '二', '三', '四', '五', '六'];

  const days = [];
  for (let i = 0; i < firstDay; i++) days.push(null);
  for (let i = 1; i <= daysInMonth; i++) days.push(i);

  return (
    <ScrollView style={styles.container}>
      <View style={styles.header}>
        <TouchableOpacity onPress={prevMonth}><Text style={styles.arrow}>‹</Text></TouchableOpacity>
        <Text style={styles.monthTitle}>{year}年{month + 1}月</Text>
        <TouchableOpacity onPress={nextMonth}><Text style={styles.arrow}>›</Text></TouchableOpacity>
      </View>

      <View style={styles.weekRow}>
        {weekDays.map(d => <Text key={d} style={styles.weekDay}>{d}</Text>)}
      </View>

      <View style={styles.grid}>
        {days.map((day, i) => {
          if (!day) return <View key={`e${i}`} style={styles.dayCell} />;
          const key = `${year}-${month}-${day}`;
          const hasPosts = postDates.has(key);
          const isToday = key === todayKey;

          return (
            <TouchableOpacity
              key={day}
              style={[styles.dayCell, isToday && styles.todayCell]}
              onPress={() => {
                const dayPosts = postDates.get(key);
                if (dayPosts?.length) {
                  navigation.navigate('PostDetail', {postId: dayPosts[0].id});
                }
              }}>
              <Text style={[styles.dayText, isToday && styles.todayText]}>{day}</Text>
              {hasPosts && <View style={styles.dot} />}
            </TouchableOpacity>
          );
        })}
      </View>

      <Text style={styles.sectionTitle}>本月约饭</Text>
      {posts
        .filter(p => {
          const d = new Date(p.dining_time);
          return d.getFullYear() === year && d.getMonth() === month;
        })
        .sort((a, b) => new Date(a.dining_time).getTime() - new Date(b.dining_time).getTime())
        .map(p => (
          <TouchableOpacity
            key={p.id}
            style={styles.postItem}
            onPress={() => navigation.navigate('PostDetail', {postId: p.id})}>
            <Text style={styles.postDate}>{new Date(p.dining_time).getDate()}日</Text>
            <View style={{flex: 1}}>
              <Text style={styles.postTitle}>{p.title}</Text>
              <Text style={styles.postInfo}>{p.cuisine_type} · {p.location_name || '待定'}</Text>
            </View>
            <View style={styles.cuisineTag}><Text style={styles.tagText}>{p.status === 'open' ? '进行中' : p.status}</Text></View>
          </TouchableOpacity>
        ))}
    </ScrollView>
  );
};

const styles = StyleSheet.create({
  container: {flex: 1, backgroundColor: '#FFF'},
  header: {flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', padding: 16},
  arrow: {fontSize: 28, color: '#FF6B35', paddingHorizontal: 16},
  monthTitle: {fontSize: 18, fontWeight: 'bold', color: '#333'},
  weekRow: {flexDirection: 'row', paddingHorizontal: 8},
  weekDay: {flex: 1, textAlign: 'center', fontSize: 13, color: '#999', paddingVertical: 8},
  grid: {flexDirection: 'row', flexWrap: 'wrap', paddingHorizontal: 8},
  dayCell: {width: '14.28%', alignItems: 'center', paddingVertical: 10},
  todayCell: {backgroundColor: '#FFF0E8', borderRadius: 20},
  dayText: {fontSize: 15, color: '#333'},
  todayText: {color: '#FF6B35', fontWeight: 'bold'},
  dot: {width: 6, height: 6, borderRadius: 3, backgroundColor: '#FF6B35', marginTop: 2},
  sectionTitle: {fontSize: 18, fontWeight: 'bold', color: '#333', padding: 16, paddingBottom: 8},
  postItem: {flexDirection: 'row', alignItems: 'center', padding: 12, marginHorizontal: 16, marginBottom: 8, backgroundColor: '#FAFAFA', borderRadius: 10},
  postDate: {fontSize: 20, fontWeight: 'bold', color: '#FF6B35', width: 44, textAlign: 'center'},
  postTitle: {fontSize: 15, fontWeight: '600', color: '#333'},
  postInfo: {fontSize: 13, color: '#999', marginTop: 2},
  cuisineTag: {backgroundColor: '#FFF0E8', paddingHorizontal: 8, paddingVertical: 4, borderRadius: 8},
  tagText: {fontSize: 12, color: '#FF6B35'},
});

export default CalendarScreen;
