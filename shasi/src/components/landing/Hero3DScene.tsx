import { useRef, useState } from "react";
import { Canvas } from "@react-three/fiber";
import { Environment } from "@react-three/drei";
import { ShasiLogo3D, type ShasiLogoPreset } from "./ShasiLogo3D";

interface Hero3DSceneProps {
  scrollProgress: () => number;
  showCrystal?: boolean;
  logoMode?: ShasiLogoPreset;
  onCycleMode?: () => void;
}

export default function Hero3DScene({
  scrollProgress,
  showCrystal = true,
  logoMode = "brand",
  onCycleMode,
}: Hero3DSceneProps) {
  const dragRotationRef = useRef({ yaw: 0, pitch: 0 });
  const dragStateRef = useRef({ active: false, x: 0, y: 0 });
  const [isDragging, setIsDragging] = useState(false);
  const [isHoveringEmblem, setIsHoveringEmblem] = useState(false);

  const cursorClass = isDragging
    ? "cursor-grabbing"
    : isHoveringEmblem
      ? "cursor-pointer"
      : "cursor-grab";

  return (
    <div
      className={`w-full h-full touch-pan-y ${cursorClass}`}
      onPointerDown={(e) => {
        dragStateRef.current = { active: true, x: e.clientX, y: e.clientY };
        setIsDragging(true);
      }}
      onPointerMove={(e) => {
        if (!dragStateRef.current.active) return;
        const dx = e.clientX - dragStateRef.current.x;
        const dy = e.clientY - dragStateRef.current.y;
        dragRotationRef.current.yaw += dx * 0.008;
        dragRotationRef.current.pitch = Math.max(
          -0.6,
          Math.min(0.6, dragRotationRef.current.pitch + dy * 0.006)
        );
        dragStateRef.current.x = e.clientX;
        dragStateRef.current.y = e.clientY;
      }}
      onPointerUp={() => {
        dragStateRef.current.active = false;
        setIsDragging(false);
      }}
      onPointerLeave={() => {
        dragStateRef.current.active = false;
        setIsDragging(false);
      }}
    >
      <Canvas
        camera={{ position: [0, 0.05, 7.2], fov: 40 }}
        dpr={[1, 2]}
        gl={{ antialias: true, alpha: true, powerPreference: "high-performance" }}
        style={{ background: "transparent" }}
      >
        <ambientLight color="#FFF9EE" intensity={0.72} />
        <pointLight color="#FFE6A3" position={[4.2, 4.5, 5.5]} intensity={2.5} distance={25} />
        <pointLight color="#F5D076" position={[-4.0, 2.0, 4.5]} intensity={1.6} distance={20} />
        <pointLight color="#B8293D" position={[-4.5, -3.5, 3.0]} intensity={2.6} distance={25} />
        <Environment preset="sunset" />
        <ShasiLogo3D
          mode={logoMode}
          scrollProgress={scrollProgress}
          dragRotationRef={dragRotationRef}
          showEmblem={showCrystal}
          onEmblemClick={onCycleMode}
          onEmblemHoverChange={setIsHoveringEmblem}
        />
      </Canvas>
    </div>
  );
}
