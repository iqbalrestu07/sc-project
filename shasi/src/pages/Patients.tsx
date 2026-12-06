import { useState, useEffect, useRef } from "react";
import { PageHeader } from "@/components/layout";
import { Card, CardContent } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { UserPlus, Search, Users, Loader2 } from "lucide-react";
import { useInfinitePatients, PATIENT_SEARCH_PLACEHOLDER } from "@/hooks/usePatients";
import { PatientFormDialog, PatientList } from "@/components/patients";
import { ServePatientDialog } from "@/components/patients/ServePatientDialog";
import { Patient } from "@/types/patient";
import { useDebounce } from "@/hooks/useDebounce";

export default function Patients() {
  const [searchQuery, setSearchQuery] = useState("");
  const limit = 20;
  const [isFormOpen, setIsFormOpen] = useState(false);
  const [editingPatient, setEditingPatient] = useState<Patient | null>(null);
  const [servingPatient, setServingPatient] = useState<Patient | null>(null);
  const loadMoreRef = useRef<HTMLDivElement | null>(null);

  const debouncedSearch = useDebounce(searchQuery, 300);
  const {
    patients,
    isLoading,
    isFetchingNextPage,
    hasNextPage,
    fetchNextPage,
    isTooShort,
  } = useInfinitePatients(debouncedSearch, limit);

  useEffect(() => {
    const el = loadMoreRef.current;
    if (!el || !hasNextPage || isFetchingNextPage) return;
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries[0]?.isIntersecting) {
          fetchNextPage();
        }
      },
      { rootMargin: "200px" }
    );
    observer.observe(el);
    return () => observer.disconnect();
  }, [hasNextPage, isFetchingNextPage, fetchNextPage]);

  const handleEdit = (patient: Patient) => {
    setEditingPatient(patient);
    setIsFormOpen(true);
  };

  const handleServe = (patient: Patient) => {
    setServingPatient(patient);
  };

  const handleCloseForm = (open: boolean) => {
    setIsFormOpen(open);
    if (!open) {
      setEditingPatient(null);
    }
  };

  return (
    <div className="p-4 sm:p-6 lg:p-8 pt-16 lg:pt-8 animate-fade-in">
      <PageHeader 
        title="Patients" 
        description="Manage your patient database"
        action={
          <Button className="gap-2" onClick={() => setIsFormOpen(true)}>
            <UserPlus className="h-4 w-4" />
            Add Patient
          </Button>
        }
      />

      {/* Search & Filters */}
      <Card className="mb-6 shadow-clinic">
        <CardContent className="p-4">
          <div className="flex flex-col sm:flex-row gap-4">
            <div className="relative flex-1">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
              <Input 
                placeholder={PATIENT_SEARCH_PLACEHOLDER}
                className="pl-10"
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
              />
            </div>
            <Button variant="outline">Filters</Button>
          </div>
          {isTooShort && (
            <p className="text-xs text-muted-foreground mt-2">
              Ketik minimal 3 huruf untuk mencari nama pasien atau nomor HP.
            </p>
          )}
        </CardContent>
      </Card>

      {/* Patient List, Loading, or Empty State */}
      {isTooShort ? (
        <Card className="shadow-clinic">
          <CardContent className="py-12 text-center text-sm text-muted-foreground">
            Input minimal 3 huruf untuk mencari nama pasien atau nomor HP.
          </CardContent>
        </Card>
      ) : isLoading ? (
        <PatientList patients={[]} onEdit={handleEdit} onServe={handleServe} isLoading={true} />
      ) : patients.length > 0 ? (
        <div className="space-y-4">
          <PatientList patients={patients} onEdit={handleEdit} onServe={handleServe} isLoading={false} />
          <div ref={loadMoreRef} className="py-3 flex justify-center">
            {isFetchingNextPage && (
              <Loader2 className="h-5 w-5 animate-spin text-muted-foreground" />
            )}
          </div>
        </div>
      ) : (
        <Card className="shadow-clinic">
          <CardContent className="py-16">
            <div className="text-center">
              <div className="mx-auto w-16 h-16 rounded-full bg-primary/10 flex items-center justify-center mb-4">
                <Users className="h-8 w-8 text-primary" />
              </div>
              <h3 className="text-lg font-medium mb-2">
                {searchQuery ? "No patients found" : "No patients yet"}
              </h3>
              <p className="text-muted-foreground mb-6 max-w-sm mx-auto">
                {searchQuery 
                  ? "Try adjusting your search terms."
                  : "Get started by adding your first patient to the system."
                }
              </p>
              {!searchQuery && (
                <Button className="gap-2" onClick={() => setIsFormOpen(true)}>
                  <UserPlus className="h-4 w-4" />
                  Add Your First Patient
                </Button>
              )}
            </div>
          </CardContent>
        </Card>
      )}

      {/* Patient Form Dialog */}
      <PatientFormDialog 
        open={isFormOpen} 
        onOpenChange={handleCloseForm}
        patient={editingPatient}
      />

      {/* Serve Patient Dialog (walk-in to queue) */}
      <ServePatientDialog
        open={!!servingPatient}
        onOpenChange={(open) => {
          if (!open) setServingPatient(null);
        }}
        patient={servingPatient}
      />
    </div>
  );
}
