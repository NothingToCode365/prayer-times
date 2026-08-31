import { useRef, useState } from "react";
import {
  LayoutChangeEvent,
  NativeScrollEvent,
  NativeSyntheticEvent,
  Pressable,
  ScrollView,
  StyleSheet,
  View,
} from "react-native";
import { colors, spacing } from "../theme";

export interface CarouselPage {
  key: string;
  label: string;
  render: () => React.ReactNode;
}

interface CarouselProps {
  pages: CarouselPage[];
  initialIndex?: number;
}

/**
 * Horizontal carousel with snap-per-page paging and indicator dots.
 * Works on web (drag + dot click) and touch. No external deps.
 * Each page is exactly `width` (measured from the container), so the
 * ScrollView content is constrained and paging works.
 */
export function Carousel({ pages, initialIndex = 0 }: CarouselProps) {
  const scrollRef = useRef<ScrollView>(null);
  const [width, setWidth] = useState(0);
  const [activeIndex, setActiveIndex] = useState(initialIndex);

  const onLayout = (e: LayoutChangeEvent) => {
    const w = e.nativeEvent.layout.width;
    if (w > 0 && w !== width) {
      setWidth(w);
    }
  };

  const onScroll = (e: NativeSyntheticEvent<NativeScrollEvent>) => {
    // Track the active page continuously so dots update while swiping,
    // not just after momentum ends (onMomentumScrollEnd is unreliable on web).
    if (width <= 0) return;
    const x = e.nativeEvent.contentOffset.x;
    const index = Math.round(x / width);
    const clamped = Math.max(0, Math.min(pages.length - 1, index));
    setActiveIndex((prev) => (prev === clamped ? prev : clamped));
  };

  const goTo = (index: number) => {
    if (!scrollRef.current || width <= 0) return;
    scrollRef.current.scrollTo({ x: index * width, animated: true });
    setActiveIndex(index);
  };

  return (
    <View style={styles.container} onLayout={onLayout}>
      <ScrollView
        ref={scrollRef}
        horizontal
        pagingEnabled
        showsHorizontalScrollIndicator={false}
        onScroll={onScroll}
        onMomentumScrollEnd={onScroll}
        scrollEventThrottle={16}
        style={styles.pager}
        contentContainerStyle={styles.pagerContent}
      >
        {width > 0 &&
          pages.map((page) => (
            <View key={page.key} style={[styles.page, { width, height: "100%" }]}>
              {page.render()}
            </View>
          ))}
      </ScrollView>

      <View style={styles.dots}>
        {pages.map((page, index) => (
          <Pressable
            key={page.key}
            accessibilityRole="button"
            accessibilityLabel={`Go to ${page.label}`}
            accessibilityState={{ selected: index === activeIndex }}
            onPress={() => goTo(index)}
            hitSlop={8}
            style={[styles.dot, index === activeIndex && styles.dotActive]}
          />
        ))}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
  },
  pager: {
    flex: 1,
  },
  pagerContent: {
    flexDirection: "row",
  },
  page: {
    flexShrink: 0,
  },
  dots: {
    flexDirection: "row",
    justifyContent: "center",
    alignItems: "center",
    gap: spacing.sm,
    paddingVertical: spacing.md,
  },
  dot: {
    width: 10,
    height: 10,
    borderRadius: 5,
    backgroundColor: colors.border,
  },
  dotActive: {
    backgroundColor: colors.accent,
    width: 20,
  },
});
