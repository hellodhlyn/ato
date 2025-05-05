import type { LoaderFunctionArgs, MetaArgs } from "react-router";
import { useLoaderData } from "react-router";
import { useEffect, useRef, useState } from "react";
import { Clock } from "feather-icons-react";
import { Calendar } from "~/components/ui/calendar";

type Point = {
  lat: number;
  lng: number;
};

export function meta({}: MetaArgs) {
  return [
    { title: "ATO" },
    { name: "description", content: "Track your location history" },
  ];
}

export function loader({}: LoaderFunctionArgs) {
  const googleMapsApiKey = process.env.GOOGLE_MAPS_API_KEY;
  if (!googleMapsApiKey) {
    throw new Error("GOOGLE_MAPS_API_KEY is not set");
  }
  return { googleMapsApiKey };
}

export default function Index() {
  const { googleMapsApiKey } = useLoaderData<typeof loader>();

  const [selectedDate, setSelectedDate] = useState<Date>(new Date());

  // Map stuff
  const [points, setPoints] = useState<Point[]>([]);
  const mapRef = useRef<any>(null);
  const polylineRef = useRef<any>(null);

  // Calendar stuff
  const [showCalendar, setShowCalendar] = useState(false);
  const [isCalendarClosing, setIsCalendarClosing] = useState(false);
  const calendarRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const initMap = () => {
      // @ts-ignore
      if ((window as any).google) {
        // @ts-ignore
        mapRef.current = new (window as any).google.maps.Map(document.getElementById("google-map"), {
          center: { lat: 37.5551, lng: 126.9707 }, // Seoul Station
          zoom: 15,
          disableDefaultUI: true,
        });
      }
    };

    if (!document.getElementById("google-maps-script")) {
      const script = document.createElement("script");
      script.id = "google-maps-script";
      script.src = `https://maps.googleapis.com/maps/api/js?key=${googleMapsApiKey}`;
      script.async = true;
      script.onload = initMap;
      document.body.appendChild(script);
    } else {
      initMap();
    }
  }, []);

  useEffect(() => {
    const since = new Date(selectedDate);
    since.setHours(0, 0, 0, 0);
    const until = new Date(selectedDate);
    until.setHours(23, 59, 59, 999);

    const params = new URLSearchParams({ since: since.toISOString(), until: until.toISOString() });
    fetch(`http://localhost:8080/api/points?${params}`)
      .then((res) => res.json())
      .then((data) => {
        setPoints(data);
      });
  }, [selectedDate]);

  useEffect(() => {
    // Draw polyline when points change and map is ready
    // @ts-ignore
    if (mapRef.current && Array.isArray(points) && points.length > 0 && (window as any).google) {
      // Remove previous polyline if exists
      if (polylineRef.current) {
        polylineRef.current.setMap(null);
      }
      const path = points.map((pt) => ({ lat: pt.lat, lng: pt.lng }));
      // @ts-ignore
      polylineRef.current = new (window as any).google.maps.Polyline({
        path,
        geodesic: true,
        strokeColor: "#ef4444",
        strokeOpacity: 1.0,
        strokeWeight: 3,
      });
      polylineRef.current.setMap(mapRef.current);
      // Optionally fit bounds to route
      if (path.length > 1) {
        // @ts-ignore
        const bounds = new (window as any).google.maps.LatLngBounds();
        path.forEach((p) => bounds.extend(p));
        mapRef.current.fitBounds(bounds);
      } else if (path.length === 1) {
        mapRef.current.setCenter(path[0]);
        mapRef.current.setZoom(15);
      }
    } else if (polylineRef.current) {
      polylineRef.current.setMap(null);
    }
  }, [points]);

  // Hide calendar when clicking outside
  useEffect(() => {
    if (!showCalendar) return;
    function handleClick(e: MouseEvent) {
      if (calendarRef.current && !calendarRef.current.contains(e.target as Node)) {
        setIsCalendarClosing(true);
        setTimeout(() => {
          setShowCalendar(false);
          setIsCalendarClosing(false);
        }, 180);
      }
    }
    document.addEventListener("mousedown", handleClick);
    return () => document.removeEventListener("mousedown", handleClick);
  }, [showCalendar]);

  // Helper to close with animation
  const closeCalendar = () => {
    setIsCalendarClosing(true);
    setTimeout(() => {
      setShowCalendar(false);
      setIsCalendarClosing(false);
    }, 180);
  };

  return (
    <div className="w-screen h-screen">
      <div id="google-map" className="w-full h-full"></div>
      <div className="absolute top-0 w-full h-full max-w-lg mx-auto p-4 xl:p-8 pointer-events-none">
        <div className="p-4 w-full flex items-center gap-2 bg-white rounded-lg shadow-lg pointer-events-auto">
          <Clock className="size-4 text-neutral-900" />
          <button
            className="text-gray-500 cursor-pointer bg-transparent border-none outline-none"
            onClick={() => setShowCalendar(true)}
            onFocus={() => setShowCalendar(true)}
          >
            {selectedDate.toLocaleDateString()}
          </button>
        </div>
        {(showCalendar || isCalendarClosing) && (
          <div
            ref={calendarRef}
            className={`w-fit my-4 z-50 pointer-events-auto bg-white rounded-lg shadow-lg transition-all duration-200 ease-out ${isCalendarClosing ? "animate-popover-out" : "animate-popover-in"}`}
          >
            <Calendar
              mode="single"
              selected={selectedDate}
              disabled={{ after: new Date() }}
              onSelect={(day) => {
                if (day) {
                  setSelectedDate(day as Date);
                  closeCalendar();
                }
              }}
            />
          </div>
        )}
      </div>
    </div>
  );
}
