#import <AVFoundation/AVFoundation.h>
#import <dispatch/dispatch.h>

int rehear_microphone_permission(void) {
    AVAuthorizationStatus status = [AVCaptureDevice authorizationStatusForMediaType:AVMediaTypeAudio];
    if (status == AVAuthorizationStatusAuthorized) return 1;
    if (status != AVAuthorizationStatusNotDetermined) return 0;

    dispatch_semaphore_t completed = dispatch_semaphore_create(0);
    __block BOOL allowed = NO;
    [AVCaptureDevice requestAccessForMediaType:AVMediaTypeAudio completionHandler:^(BOOL granted) {
        allowed = granted;
        dispatch_semaphore_signal(completed);
    }];
    dispatch_semaphore_wait(completed, DISPATCH_TIME_FOREVER);
    return allowed ? 1 : 0;
}
